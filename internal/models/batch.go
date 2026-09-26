package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Batch struct {
	ID        string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	Name      string         `gorm:"unique;not null" json:"name" binding:"required"`
	Number    uint           `gorm:"not null" json:"number" binding:"required"` 
	Branch    string         `gorm:"not null;check:branch IN ('Deli Serdang', 'Sukoharjo')" json:"branch" binding:"required"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (b *Batch) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return
}