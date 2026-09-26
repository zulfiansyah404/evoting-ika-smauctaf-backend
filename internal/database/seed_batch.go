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

func seedBatchesIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Batch{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	seedJSON, err := loadBatchSeedJSON()
	if err != nil {
		return err
	}
	if strings.TrimSpace(seedJSON) == "" {
		return nil
	}

	var batches []models.Batch
	if err := json.Unmarshal([]byte(seedJSON), &batches); err != nil {
		return fmt.Errorf("format JSON seed batch tidak valid: %w", err)
	}
	if len(batches) == 0 {
		return nil
	}

	for i := range batches {
		if batches[i].ID == "" {
			batches[i].ID = uuid.NewString()
		}
		if strings.TrimSpace(batches[i].Name) == "" {
			return fmt.Errorf("batch index %d memiliki name kosong", i)
		}
		if strings.TrimSpace(batches[i].Branch) == "" {
			return fmt.Errorf("batch index %d memiliki branch kosong", i)
		}
		if batches[i].Number == 0 {
			return fmt.Errorf("batch index %d memiliki number tidak valid", i)
		}
	}

	if err := db.Create(&batches).Error; err != nil {
		return err
	}

	return nil
}

func loadBatchSeedJSON() (string, error) {
	if raw := strings.TrimSpace(os.Getenv("BATCH_SEED_JSON")); raw != "" {
		return raw, nil
	}

	seedFile := strings.TrimSpace(os.Getenv("BATCH_SEED_FILE"))
	if seedFile == "" {
		return "", nil
	}

	data, err := os.ReadFile(seedFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}

	return string(data), nil
}
