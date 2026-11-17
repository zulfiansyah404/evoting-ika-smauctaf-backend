package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type seedUserItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Email    *string `json:"email"`
	Number   *string `json:"number"`
	Password string  `json:"password"`
	Role     string  `json:"role"`
	IDBatch  *string `json:"id_batch"`
}

func seedUsersIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	seedJSON, err := loadUserSeedJSON()
	if err != nil {
		return err
	}
	if strings.TrimSpace(seedJSON) == "" {
		return nil
	}

	var seedItems []seedUserItem
	if err := json.Unmarshal([]byte(seedJSON), &seedItems); err != nil {
		return fmt.Errorf("format JSON seed user tidak valid: %w", err)
	}
	if len(seedItems) == 0 {
		return nil
	}

	users := make([]models.User, len(seedItems))
	for i, item := range seedItems {
		userID := item.ID
		if userID == "" {
			userID = uuid.NewString()
		}
		hasEmail := item.Email != nil && strings.TrimSpace(*item.Email) != ""
		hasNumber := item.Number != nil && strings.TrimSpace(*item.Number) != ""
		if !hasEmail && !hasNumber {
			return fmt.Errorf("user index %d harus memiliki minimal email atau nomor telepon", i)
		}
		if strings.TrimSpace(item.Password) == "" {
			return fmt.Errorf("user index %d memiliki password kosong", i)
		}
		if strings.TrimSpace(item.Role) == "" {
			return fmt.Errorf("user index %d memiliki role kosong", i)
		}

		users[i] = models.User{
			ID:           userID,
			Name:         item.Name,
			Email:        item.Email,
			Number:       item.Number,
			PasswordHash: item.Password,
			Role:         item.Role,
			IDBatch:      item.IDBatch,
		}
	}

	if err := db.Create(&users).Error; err != nil {
		return err
	}

	return nil
}

func loadUserSeedJSON() (string, error) {
	if raw := strings.TrimSpace(os.Getenv("USER_SEED_JSON")); raw != "" {
		return raw, nil
	}
	if filePath := strings.TrimSpace(os.Getenv("USER_SEED_FILE")); filePath != "" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("gagal membaca file seed user: %w", err)
		}
		return string(data), nil
	}
	return "", errors.New("tidak ada data seed user yang ditemukan")
}
