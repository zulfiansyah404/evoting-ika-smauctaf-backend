package models

import (
	"time"
)

type Candidate struct {
	ID              string    `json:"id" gorm:"type:varchar(10);primaryKey"`
	ElectionID      uint      `json:"election_id"`
	CandidateNumber int       `json:"number" gorm:"unique;not null"`
	Name            string    `json:"name" gorm:"type:varchar(150);not null"`
	Batch           string    `json:"batch" gorm:"type:varchar(50);not null"`
	Vision          string    `json:"vision" gorm:"type:text;not null"`
	Mission         string    `json:"mission" gorm:"type:text;not null"`
	Initials        string    `json:"initials" gorm:"type:varchar(10);not null"`
	CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}