package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/config"
	"evoting-ika-smauctaf-backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const MinUserPasswordLength = 8

var (
	ErrUserNotFound           = errors.New("Pengguna tidak ditemukan")
	ErrAdminNotEligible       = errors.New("Tautan aktivasi tidak tersedia untuk akun admin")
	ErrForbiddenRole          = errors.New("Operator hanya berwenang membuat tautan aktivasi untuk akun voter")
	ErrUserAlreadyActivated   = errors.New("Akun ini sudah aktif dan tidak dapat dibuatkan tautan aktivasi baru")
	ErrInvalidActivationToken = errors.New("Tautan aktivasi tidak valid")
	ErrActivationTokenExpired = errors.New("Tautan aktivasi telah kedaluwarsa. Silakan minta tautan baru kepada panitia")
	ErrActivationTokenUsed    = errors.New("Tautan aktivasi sudah pernah digunakan")
	ErrActivationTokenRevoked = errors.New("Tautan aktivasi sudah tidak berlaku karena telah diganti dengan tautan baru")
	ErrPasswordTooShort       = fmt.Errorf("Kata sandi baru minimal %d karakter", MinUserPasswordLength)
)

type ActivationService struct {
	DB *gorm.DB
}

func NewActivationService(db *gorm.DB) *ActivationService {
	return &ActivationService{DB: db}
}

type ActivationLinkResult struct {
	UserID        string    `json:"user_id"`
	Name          string    `json:"name"`
	Email         *string   `json:"email"`
	Number        *string   `json:"number"`
	Role          string    `json:"role"`
	BatchName     string    `json:"batch_name"`
	ActivationURL string    `json:"activation_url"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type BulkActivationLinkResult struct {
	Items          []ActivationLinkResult `json:"items"`
	GeneratedCount int                    `json:"generated_count"`
	SkippedCount   int                    `json:"skipped_count"`
}

type ActivationPreview struct {
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Email     *string   `json:"email"`
	Number    *string   `json:"number"`
	Role      string    `json:"role"`
	BatchName string    `json:"batch_name"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GenerateRawActivationToken membuat 32 byte acak kriptografis dalam format base64url.
func GenerateRawActivationToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gagal membuat token acak: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashActivationToken menghitung SHA-256 hex dari raw token untuk disimpan di database.
func HashActivationToken(rawToken string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(rawToken)))
	return hex.EncodeToString(sum[:])
}

// BuildActivationURL menyusun tautan lengkap halaman aktivasi frontend.
func BuildActivationURL(rawToken string) string {
	return fmt.Sprintf("%s/activate?token=%s", config.GetFrontendBaseURL(), url.QueryEscape(rawToken))
}

// CheckActivationEligibility memvalidasi apakah user berhak dibuatkan tautan aktivasi.
// Hanya berlaku untuk user non-admin yang belum aktif (activated_at == nil).
func CheckActivationEligibility(targetRole string, activatedAt *time.Time, actorRole string) error {
	if targetRole == "admin" {
		return ErrAdminNotEligible
	}
	if actorRole == "operator" && targetRole != "voter" {
		return ErrForbiddenRole
	}
	if activatedAt != nil {
		return ErrUserAlreadyActivated
	}
	return nil
}

// ValidateTokenState memeriksa status masa berlaku, pemakaian, dan pencabutan token.
func ValidateTokenState(token *models.UserActivationToken, user *models.User, now time.Time) error {
	if token == nil || user == nil {
		return ErrInvalidActivationToken
	}
	if user.Role == "admin" {
		return ErrAdminNotEligible
	}
	if token.UsedAt != nil || user.ActivatedAt != nil {
		return ErrActivationTokenUsed
	}
	if token.RevokedAt != nil {
		return ErrActivationTokenRevoked
	}
	if !token.ExpiresAt.After(now) {
		return ErrActivationTokenExpired
	}
	return nil
}

// GenerateForUserTx membuat token aktivasi baru untuk user di dalam transaksi DB yang sudah berjalan.
func (s *ActivationService) GenerateForUserTx(tx *gorm.DB, user *models.User, actorID *string, actorRole string) (*ActivationLinkResult, error) {
	if err := CheckActivationEligibility(user.Role, user.ActivatedAt, actorRole); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	// Revoke semua token aktif sebelumnya milik user ini
	if err := tx.Model(&models.UserActivationToken{}).
		Where("user_id = ? AND used_at IS NULL AND revoked_at IS NULL", user.ID).
		Update("revoked_at", now).Error; err != nil {
		return nil, fmt.Errorf("gagal mencabut token aktivasi lama: %w", err)
	}

	rawToken, err := GenerateRawActivationToken()
	if err != nil {
		return nil, err
	}

	expiresAt := now.Add(config.GetActivationTokenTTL())
	tokenRecord := models.UserActivationToken{
		UserID:    user.ID,
		TokenHash: HashActivationToken(rawToken),
		ExpiresAt: expiresAt,
		CreatedBy: actorID,
	}

	if err := tx.Create(&tokenRecord).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan token aktivasi: %w", err)
	}

	batchName := ""
	if user.Batch != nil {
		batchName = user.Batch.Name
	}

	return &ActivationLinkResult{
		UserID:        user.ID,
		Name:          user.Name,
		Email:         user.Email,
		Number:        user.Number,
		Role:          user.Role,
		BatchName:     batchName,
		ActivationURL: BuildActivationURL(rawToken),
		ExpiresAt:     expiresAt,
	}, nil
}

// GenerateForUser membuat atau membuat ulang link aktivasi untuk satu user non-admin yang belum aktif.
func (s *ActivationService) GenerateForUser(ctx context.Context, userID string, actorID *string, actorRole string) (*ActivationLinkResult, error) {
	var user models.User
	if err := s.DB.WithContext(ctx).Preload("Batch").First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	var result *ActivationLinkResult
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res, err := s.GenerateForUserTx(tx, &user, actorID, actorRole)
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// BulkGenerate membuat link aktivasi secara massal hanya untuk user non-admin yang belum aktif.
func (s *ActivationService) BulkGenerate(ctx context.Context, userIDs []string, batchID string, actorID *string, actorRole string) (*BulkActivationLinkResult, error) {
	query := s.DB.WithContext(ctx).Model(&models.User{}).Preload("Batch")

	var cleanIDs []string
	for _, id := range userIDs {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			cleanIDs = append(cleanIDs, trimmed)
		}
	}

	if len(cleanIDs) > 0 {
		query = query.Where("id IN ?", cleanIDs)
	}
	if trimmedBatch := strings.TrimSpace(batchID); trimmedBatch != "" {
		query = query.Where("id_batch = ?", trimmedBatch)
	}

	var candidates []models.User
	if err := query.Order("name ASC").Find(&candidates).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar pengguna: %w", err)
	}

	result := &BulkActivationLinkResult{
		Items: make([]ActivationLinkResult, 0, len(candidates)),
	}

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range candidates {
			u := &candidates[i]
			if err := CheckActivationEligibility(u.Role, u.ActivatedAt, actorRole); err != nil {
				result.SkippedCount++
				continue
			}
			item, err := s.GenerateForUserTx(tx, u, actorID, actorRole)
			if err != nil {
				return err
			}
			result.Items = append(result.Items, *item)
			result.GeneratedCount++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ValidateToken memverifikasi raw token dan mengembalikan pratinjau data akun untuk halaman aktivasi.
func (s *ActivationService) ValidateToken(ctx context.Context, rawToken string) (*ActivationPreview, error) {
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return nil, ErrInvalidActivationToken
	}

	tokenHash := HashActivationToken(trimmed)
	var tokenRecord models.UserActivationToken
	if err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("User.Batch").
		Where("token_hash = ?", tokenHash).
		First(&tokenRecord).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidActivationToken
		}
		return nil, err
	}

	if err := ValidateTokenState(&tokenRecord, tokenRecord.User, time.Now().UTC()); err != nil {
		return nil, err
	}

	batchName := ""
	if tokenRecord.User.Batch != nil {
		batchName = tokenRecord.User.Batch.Name
	}

	return &ActivationPreview{
		UserID:    tokenRecord.User.ID,
		Name:      tokenRecord.User.Name,
		Email:     tokenRecord.User.Email,
		Number:    tokenRecord.User.Number,
		Role:      tokenRecord.User.Role,
		BatchName: batchName,
		ExpiresAt: tokenRecord.ExpiresAt,
	}, nil
}

// ActivateAccount memverifikasi token secara atomik, menyimpan password hash baru, dan mengaktifkan akun.
func (s *ActivationService) ActivateAccount(ctx context.Context, rawToken string, newPassword string) (*models.User, error) {
	trimmedToken := strings.TrimSpace(rawToken)
	if trimmedToken == "" {
		return nil, ErrInvalidActivationToken
	}
	if len(newPassword) < MinUserPasswordLength {
		return nil, ErrPasswordTooShort
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi kata sandi: %w", err)
	}

	tokenHash := HashActivationToken(trimmedToken)
	var activatedUser models.User

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tokenRecord models.UserActivationToken
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", tokenHash).
			First(&tokenRecord).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidActivationToken
			}
			return err
		}

		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, "id = ?", tokenRecord.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidActivationToken
			}
			return err
		}

		now := time.Now().UTC()
		if err := ValidateTokenState(&tokenRecord, &user, now); err != nil {
			return err
		}

		if err := tx.Model(&user).Updates(map[string]interface{}{
			"password_hash": string(hashed),
			"activated_at":  now,
		}).Error; err != nil {
			return fmt.Errorf("gagal mengaktifkan akun pengguna: %w", err)
		}

		if err := tx.Model(&tokenRecord).Update("used_at", now).Error; err != nil {
			return fmt.Errorf("gagal menandai token aktivasi telah digunakan: %w", err)
		}

		user.PasswordHash = string(hashed)
		user.ActivatedAt = &now
		activatedUser = user
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &activatedUser, nil
}
