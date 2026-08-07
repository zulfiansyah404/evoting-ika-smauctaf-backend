package models

import (
	"time"
)

type Candidate struct {
	ID              string    `json:"id" gorm:"type:varchar(10);primaryKey"`
	ElectionID      uint      `json:"election_id" binding:"required" gorm:"not null"`
	Name            string    `json:"name" gorm:"type:varchar(150);not null" binding:"required"`
	Batch           string    `json:"batch" gorm:"type:varchar(50);not null" binding:"required"`
	Vision          string    `json:"vision" gorm:"type:text;not null" binding:"required"`
	Mission         string    `json:"mission" gorm:"type:text;not null" binding:"required"`
	Initials        string    `json:"initials" gorm:"type:varchar(10);not null" binding:"required"`
	CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}