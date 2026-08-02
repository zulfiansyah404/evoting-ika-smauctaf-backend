package models

import (
    "time"
    "gorm.io/gorm"
)

type Ballot struct {
    ID          uint           `gorm:"primaryKey" json:"id"`
    ElectionID  uint           `gorm:"not null" json:"election_id"`
    CandidateID uint           `gorm:"not null" json:"candidate_id"`
    UserID      uint           `gorm:"not null" json:"user_id"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}
