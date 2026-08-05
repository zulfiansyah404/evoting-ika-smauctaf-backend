package models

import (
    "time"
)

type Ballot struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ElectionID  uint      `gorm:"not null" json:"election_id"`
	CandidateID uint      `gorm:"not null" json:"candidate_id"`
	Batch       string    `gorm:"not null;type:varchar(50)" json:"batch"` // Untuk keperluan K-Anonymity (One Batch One Vote)
	ReceiptCode string    `gorm:"unique;not null;type:varchar(50)" json:"receipt_code"`
	Signature   string    `gorm:"not null" json:"signature"`
	CreatedAt   time.Time `json:"created_at"`
}

type VoterLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"uniqueIndex:idx_user_election;not null" json:"user_id"`
	ElectionID uint      `gorm:"uniqueIndex:idx_user_election;not null" json:"election_id"`
	VotedAt    time.Time `json:"voted_at"`
}

