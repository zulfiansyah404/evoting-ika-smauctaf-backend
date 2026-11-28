package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserActivationToken struct {
	ID        string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	UserID    string     `gorm:"type:uuid;not null;index" json:"user_id"`
	User      *User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID" json:"-"`
	TokenHash string     `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `gorm:"not null;index" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedBy *string    `gorm:"type:uuid" json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
}

func (t *UserActivationToken) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	return nil
}
