package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditLog struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	UserID    *string   `gorm:"type:uuid;index" json:"user_id"`
	UserName  string    `gorm:"type:varchar(255)" json:"user_name"`
	UserRole  string    `gorm:"type:varchar(50)" json:"user_role"`
	Action    string    `gorm:"type:varchar(50);not null;index" json:"action"`  // CREATE, UPDATE, DELETE, LOGIN
	Entity    string    `gorm:"type:varchar(100);not null;index" json:"entity"` // user, batch, election, candidate, auth
	EntityID  string    `gorm:"type:varchar(255);index" json:"entity_id"`
	Details   string    `gorm:"type:text" json:"details"`
	IPAddress string    `gorm:"type:varchar(50)" json:"ip_address"`
	UserAgent string    `gorm:"type:varchar(255)" json:"user_agent"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (a *AuditLog) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return
}
