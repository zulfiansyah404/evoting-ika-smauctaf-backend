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

	var users []models.User
	if err := json.Unmarshal([]byte(seedJSON), &users); err != nil {
		return fmt.Errorf("format JSON seed user tidak valid: %w", err)
	}
	if len(users) == 0 {
		return nil
	}

	for i := range users {
		if users[i].ID == "" {
			users[i].ID = uuid.NewString()
		}
		hasEmail := users[i].Email != nil && strings.TrimSpace(*users[i].Email) != ""
		hasNumber := users[i].Number != nil && strings.TrimSpace(*users[i].Number) != ""
		if !hasEmail && !hasNumber {
			return fmt.Errorf("user index %d harus memiliki minimal email atau nomor telepon", i)
		}
		if strings.TrimSpace(users[i].PasswordHash) == "" {
			return fmt.Errorf("user index %d memiliki password kosong", i)
		}
		if strings.TrimSpace(users[i].Role) == "" {
			return fmt.Errorf("user index %d memiliki role kosong", i)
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
