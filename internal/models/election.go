package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	ElectionStatusInactive = "inactive"
	ElectionStatusActive   = "active"
	ElectionStatusComplete = "complete"
)

type Election struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	Name        string         `gorm:"unique;not null" json:"name" binding:"required"`
	Description string         `json:"description"`
	StartTime   time.Time      `gorm:"not null" json:"start_time" binding:"required"`
	EndTime     time.Time      `gorm:"not null" json:"end_time" binding:"required"`
	Status      string         `gorm:"type:varchar(20);not null;default:'inactive'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (e *Election) BeforeCreate(tx *gorm.DB) (err error) {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	return
}
