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
	ID             string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	Name           string         `gorm:"not null" json:"name" binding:"required"`
	Question       string         `gorm:"type:text;not null" json:"question"`
	Description    string         `json:"description"`
	ImageURL       string         `gorm:"type:text" json:"image_url"`
	StartTime      time.Time      `gorm:"not null" json:"start_time" binding:"required"`
	EndTime        time.Time      `gorm:"not null" json:"end_time" binding:"required"`
	Status         string         `gorm:"type:varchar(20);not null;default:'inactive'" json:"status"`
	EnableFeedback bool           `gorm:"default:false" json:"enable_feedback"`
	FeedbackPrompt string         `gorm:"type:text" json:"feedback_prompt"`
	Questions      []Question     `gorm:"foreignKey:IDElection;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (e *Election) BeforeCreate(tx *gorm.DB) (err error) {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	return
}
