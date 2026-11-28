package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
)

func TestGenerateRawActivationTokenAndHash(t *testing.T) {
	t1, err := GenerateRawActivationToken()
	if err != nil {
		t.Fatalf("GenerateRawActivationToken failed: %v", err)
	}
	t2, err := GenerateRawActivationToken()
	if err != nil {
		t.Fatalf("GenerateRawActivationToken second call failed: %v", err)
	}

	if len(t1) < 40 {
		t.Errorf("expected high-entropy base64url token (>=40 chars), got len=%d", len(t1))
	}
	if t1 == t2 {
		t.Errorf("expected two generated tokens to be distinct")
	}

	h1 := HashActivationToken(t1)
	if len(h1) != 64 {
		t.Errorf("expected 64-char SHA-256 hex digest, got len=%d", len(h1))
	}
	if h1 == t1 {
		t.Errorf("hash must not equal raw token")
	}
	if HashActivationToken("  "+t1+"  ") != h1 {
		t.Errorf("HashActivationToken should trim surrounding whitespace")
	}
}

func TestBuildActivationURL(t *testing.T) {
	t.Setenv("FRONTEND_BASE_URL", "https://evoting.ikasmauctaf.org/")
	got := BuildActivationURL("abc123_-XYZ")
	want := "https://evoting.ikasmauctaf.org/activate?token=abc123_-XYZ"
	if got != want {
		t.Errorf("BuildActivationURL() = %q, want %q", got, want)
	}
}

func TestCheckActivationEligibility(t *testing.T) {
	now := time.Now().UTC()

	cases := []struct {
		name        string
		targetRole  string
		activatedAt *time.Time
		actorRole   string
		wantErr     error
	}{
		{
			name:        "admin target is always rejected",
			targetRole:  "admin",
			activatedAt: nil,
			actorRole:   "admin",
			wantErr:     ErrAdminNotEligible,
		},
		{
			name:        "already activated voter is rejected",
			targetRole:  "voter",
			activatedAt: &now,
			actorRole:   "admin",
			wantErr:     ErrUserAlreadyActivated,
		},
		{
			name:        "operator cannot generate link for operator",
			targetRole:  "operator",
			activatedAt: nil,
			actorRole:   "operator",
			wantErr:     ErrForbiddenRole,
		},
		{
			name:        "operator can generate link for pending voter",
			targetRole:  "voter",
			activatedAt: nil,
			actorRole:   "operator",
			wantErr:     nil,
		},
		{
			name:        "admin can generate link for pending operator",
			targetRole:  "operator",
			activatedAt: nil,
			actorRole:   "admin",
			wantErr:     nil,
		},
		{
			name:        "admin can generate link for pending voter",
			targetRole:  "voter",
			activatedAt: nil,
			actorRole:   "admin",
			wantErr:     nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckActivationEligibility(tc.targetRole, tc.activatedAt, tc.actorRole)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("CheckActivationEligibility() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateTokenState(t *testing.T) {
	now := time.Now().UTC()
	future := now.Add(24 * time.Hour)
	past := now.Add(-1 * time.Hour)

	pendingVoter := &models.User{ID: "u1", Role: "voter", ActivatedAt: nil}
	activeVoter := &models.User{ID: "u2", Role: "voter", ActivatedAt: &past}
	adminUser := &models.User{ID: "u3", Role: "admin", ActivatedAt: nil}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: future}, pendingVoter, now); err != nil {
		t.Errorf("expected valid token state, got %v", err)
	}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: future}, adminUser, now); !errors.Is(err, ErrAdminNotEligible) {
		t.Errorf("expected ErrAdminNotEligible for admin user, got %v", err)
	}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: future}, activeVoter, now); !errors.Is(err, ErrActivationTokenUsed) {
		t.Errorf("expected ErrActivationTokenUsed for already activated user, got %v", err)
	}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: future, UsedAt: &past}, pendingVoter, now); !errors.Is(err, ErrActivationTokenUsed) {
		t.Errorf("expected ErrActivationTokenUsed when UsedAt is set, got %v", err)
	}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: future, RevokedAt: &past}, pendingVoter, now); !errors.Is(err, ErrActivationTokenRevoked) {
		t.Errorf("expected ErrActivationTokenRevoked when RevokedAt is set, got %v", err)
	}

	if err := ValidateTokenState(&models.UserActivationToken{ExpiresAt: past}, pendingVoter, now); !errors.Is(err, ErrActivationTokenExpired) {
		t.Errorf("expected ErrActivationTokenExpired when expired, got %v", err)
	}

	if err := ValidateTokenState(nil, pendingVoter, now); !errors.Is(err, ErrInvalidActivationToken) {
		t.Errorf("expected ErrInvalidActivationToken for nil token, got %v", err)
	}
}

func TestActivateAccount_ValidatesInputsBeforeDB(t *testing.T) {
	svc := NewActivationService(nil)

	if _, err := svc.ActivateAccount(t.Context(), "   ", "password123"); !errors.Is(err, ErrInvalidActivationToken) {
		t.Errorf("expected ErrInvalidActivationToken for empty token, got %v", err)
	}

	if _, err := svc.ActivateAccount(t.Context(), "valid-token", "short"); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("expected ErrPasswordTooShort for <8 char password, got %v", err)
	}

	if !strings.Contains(ErrPasswordTooShort.Error(), "8") {
		t.Errorf("expected ErrPasswordTooShort message to mention 8 chars, got %q", ErrPasswordTooShort.Error())
	}
}
