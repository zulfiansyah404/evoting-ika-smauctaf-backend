package config

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestValidateAPISecrets(t *testing.T) {
	origJWT := os.Getenv("JWT_SECRET")
	origBallot := os.Getenv("BALLOT_SECRET")
	defer func() {
		os.Setenv("JWT_SECRET", origJWT)
		os.Setenv("BALLOT_SECRET", origBallot)
	}()

	validSecret32 := "super_secret_key_with_at_least_32_characters!"

	t.Run("Valid secrets should pass", func(t *testing.T) {
		os.Setenv("JWT_SECRET", validSecret32)
		os.Setenv("BALLOT_SECRET", validSecret32)

		err := ValidateAPISecrets()
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}
	})

	t.Run("Empty JWT_SECRET should fail", func(t *testing.T) {
		os.Setenv("JWT_SECRET", "")
		os.Setenv("BALLOT_SECRET", validSecret32)

		err := ValidateAPISecrets()
		if !errors.Is(err, ErrJWTSecretTooShort) {
			t.Fatalf("expected ErrJWTSecretTooShort, got: %v", err)
		}
	})

	t.Run("Short JWT_SECRET (<32 chars) should fail", func(t *testing.T) {
		os.Setenv("JWT_SECRET", "too_short_secret")
		os.Setenv("BALLOT_SECRET", validSecret32)

		err := ValidateAPISecrets()
		if !errors.Is(err, ErrJWTSecretTooShort) {
			t.Fatalf("expected ErrJWTSecretTooShort, got: %v", err)
		}
	})

	t.Run("Empty BALLOT_SECRET should fail", func(t *testing.T) {
		os.Setenv("JWT_SECRET", validSecret32)
		os.Setenv("BALLOT_SECRET", "")

		err := ValidateAPISecrets()
		if !errors.Is(err, ErrBallotSecretTooShort) {
			t.Fatalf("expected ErrBallotSecretTooShort, got: %v", err)
		}
	})

	t.Run("Short BALLOT_SECRET (<32 chars) should fail", func(t *testing.T) {
		os.Setenv("JWT_SECRET", validSecret32)
		os.Setenv("BALLOT_SECRET", "short_ballot_key")

		err := ValidateAPISecrets()
		if !errors.Is(err, ErrBallotSecretTooShort) {
			t.Fatalf("expected ErrBallotSecretTooShort, got: %v", err)
		}
	})
}

func TestValidateWorkerSecrets(t *testing.T) {
	origBallot := os.Getenv("BALLOT_SECRET")
	defer os.Setenv("BALLOT_SECRET", origBallot)

	validSecret32 := "super_secret_key_with_at_least_32_characters!"

	t.Run("Valid BALLOT_SECRET should pass for worker", func(t *testing.T) {
		os.Setenv("BALLOT_SECRET", validSecret32)
		err := ValidateWorkerSecrets()
		if err != nil {
			t.Fatalf("expected nil error, got: %v", err)
		}
	})

	t.Run("Short BALLOT_SECRET should fail for worker", func(t *testing.T) {
		os.Setenv("BALLOT_SECRET", "short")
		err := ValidateWorkerSecrets()
		if !errors.Is(err, ErrBallotSecretTooShort) {
			t.Fatalf("expected ErrBallotSecretTooShort, got: %v", err)
		}
	})
}

func TestGetDBSSLModeAndDSN(t *testing.T) {
	origMode := os.Getenv("DB_SSLMODE")
	origCert := os.Getenv("DB_SSLROOTCERT")
	defer func() {
		os.Setenv("DB_SSLMODE", origMode)
		os.Setenv("DB_SSLROOTCERT", origCert)
	}()

	os.Unsetenv("DB_SSLMODE")
	os.Unsetenv("DB_SSLROOTCERT")

	mode, err := GetDBSSLMode()
	if err != nil || mode != "require" {
		t.Fatalf("expected default sslmode 'require', got %q (err=%v)", mode, err)
	}

	os.Setenv("DB_SSLMODE", "verify-full")
	os.Setenv("DB_SSLROOTCERT", "/etc/ssl/certs/ca.crt")
	dsn, err := BuildPostgresDSN()
	if err != nil {
		t.Fatalf("BuildPostgresDSN unexpected error: %v", err)
	}
	if !strings.Contains(dsn, "sslmode=verify-full") || !strings.Contains(dsn, "sslrootcert=/etc/ssl/certs/ca.crt") {
		t.Fatalf("unexpected DSN: %s", dsn)
	}

	os.Setenv("DB_SSLMODE", "invalid-mode")
	if _, err := GetDBSSLMode(); err == nil {
		t.Fatalf("expected error for invalid DB_SSLMODE")
	}
}

func TestValidateAdminPassword(t *testing.T) {
	cases := []struct {
		name    string
		pwd     string
		wantErr bool
	}{
		{"empty", "", true},
		{"weak default admin123", "admin123", true},
		{"too short", "Abc123!", true},
		{"missing uppercase", "strongpass123!", true},
		{"missing digit or symbol", "StrongPasswordOnly", true},
		{"valid strong password", "StrongAdmin!2026", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateAdminPassword(tc.pwd)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateAdminPassword(%q) err=%v, wantErr=%v", tc.pwd, err, tc.wantErr)
			}
		})
	}
}
