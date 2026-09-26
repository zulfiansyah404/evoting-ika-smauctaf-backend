package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Ballot struct {
	ID          string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	ElectionID  string    `gorm:"type:uuid;not null" json:"election_id"`
	Election    Election  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:ElectionID;references:ID" json:"election"`
	CandidateID string    `gorm:"type:uuid;not null" json:"candidate_id"`
	Candidate   Candidate `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:CandidateID;references:ID" json:"candidate"`
	BatchID     string    `gorm:"type:uuid;not null" json:"batch_id"`
	Batch       Batch     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:BatchID;references:ID" json:"batch"`
	ReceiptCode string    `gorm:"unique;not null;type:varchar(255)" json:"receipt_code"`
	Signature   string    `gorm:"not null" json:"signature"`
}

func (b *Ballot) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return
}

type VoterLog struct {
	ID         string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	UserID     string    `gorm:"type:uuid;uniqueIndex:idx_user_election;not null" json:"user_id"`
	User       User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:UserID;references:ID" json:"user"`
	ElectionID string    `gorm:"type:uuid;uniqueIndex:idx_user_election;not null" json:"election_id"`
	Election   Election  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:ElectionID;references:ID" json:"election"`
	VotedAt    time.Time `json:"voted_at"`
}

func (vl *VoterLog) BeforeCreate(tx *gorm.DB) (err error) {
	if vl.ID == "" {
		vl.ID = uuid.NewString()
	}
	return
}
