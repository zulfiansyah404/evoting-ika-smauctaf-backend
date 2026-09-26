package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Candidate struct {
	ID string `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`

	IDElection string   `gorm:"type:uuid;not null;uniqueIndex:idx_election_user" json:"id_election" binding:"required"`
	Election   Election `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:IDElection;references:ID" json:"election"`
	IDUser     string   `gorm:"type:uuid;not null;uniqueIndex:idx_election_user" json:"id_user" binding:"required"`
	User       User     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:IDUser;references:ID" json:"user"`

	Vision    string    `json:"vision" gorm:"type:text;not null" binding:"required"`
	Mission   string    `json:"mission" gorm:"type:text;not null" binding:"required"`
	Initials  string    `json:"initials" gorm:"type:varchar(10);not null" binding:"required"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Candidate) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return
}
