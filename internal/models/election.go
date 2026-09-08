package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	ElectionStatusInactive = "inactive"
	ElectionStatusActive   = "active"
	ElectionStatusComplete = "complete"
)

type Election struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"unique;not null" json:"name" binding:"required"`
	Description string         `json:"description"`
	StartTime   time.Time      `gorm:"not null" json:"start_time" binding:"required"`
	EndTime     time.Time      `gorm:"not null" json:"end_time" binding:"required"`
	Status      string         `gorm:"type:varchar(20);not null;default:'inactive'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
