package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Question struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	IDElection  string         `gorm:"type:uuid;not null;index" json:"id_election" binding:"required"`
	Election    *Election      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:IDElection;references:ID" json:"election,omitempty"`
	Title       string         `gorm:"type:text;not null" json:"title" binding:"required"`
	Description string         `gorm:"type:text" json:"description"`
	OrderNumber int            `gorm:"default:1" json:"order_number"`
	IsRequired  bool           `gorm:"default:true" json:"is_required"`
	Candidates  []Candidate    `gorm:"foreignKey:IDQuestion;constraint:OnDelete:CASCADE" json:"candidates,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (q *Question) BeforeCreate(tx *gorm.DB) (err error) {
	if q.ID == "" {
		q.ID = uuid.NewString()
	}
	return
}
