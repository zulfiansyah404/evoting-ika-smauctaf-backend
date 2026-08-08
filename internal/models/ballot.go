package models

import (
	"time"
)

type Ballot struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ElectionID  uint      `gorm:"not null" json:"election_id"`
	Election    Election  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:ElectionID;references:ID" json:"election"`
	CandidateID uint      `gorm:"not null" json:"candidate_id"`
	Candidate   Candidate `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:CandidateID;references:ID" json:"candidate"`
	BatchID     uint      `gorm:"not null" json:"batch_id"`
	Batch       Batch     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:BatchID;references:ID" json:"batch"`
	ReceiptCode string    `gorm:"unique;not null;type:varchar(50)" json:"receipt_code"`
	Signature   string    `gorm:"not null" json:"signature"`
	CreatedAt   time.Time `json:"created_at"`
}

type VoterLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"uniqueIndex:idx_user_election;not null" json:"user_id"`
	User       User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:UserID;references:ID" json:"user"`
	ElectionID uint      `gorm:"uniqueIndex:idx_user_election;not null" json:"election_id"`
	Election   Election  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:ElectionID;references:ID" json:"election"`
	VotedAt    time.Time `json:"voted_at"`
}
