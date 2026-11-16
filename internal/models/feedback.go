package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Feedback struct {
	ID         string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	ElectionID string    `gorm:"type:uuid;not null;index" json:"election_id"`
	Election   Election  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ElectionID;references:ID" json:"election,omitempty"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

func (f *Feedback) BeforeCreate(tx *gorm.DB) (err error) {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	return
}
