package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Candidate struct {
	ID string `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`

	IDElection string   `gorm:"type:uuid;not null;index" json:"id_election" binding:"required"`
	Election   Election `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:IDElection;references:ID" json:"election"`

	IDQuestion *string   `gorm:"type:uuid;index" json:"id_question"`
	Question   *Question `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:IDQuestion;references:ID" json:"question,omitempty"`

	Label       string  `gorm:"type:varchar(255);not null" json:"label"`
	Description string  `gorm:"type:text" json:"description"`
	ImageURL    string  `gorm:"type:text" json:"image_url"`
	OrderNumber int     `gorm:"default:1" json:"order_number"`

	IDUser *string `gorm:"type:uuid" json:"id_user"`
	User   *User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;foreignKey:IDUser;references:ID" json:"user,omitempty"`

	Vision    string    `json:"vision" gorm:"type:text"`
	Mission   string    `json:"mission" gorm:"type:text"`
	Initials  string    `json:"initials" gorm:"type:varchar(20)"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Candidate) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return
}
