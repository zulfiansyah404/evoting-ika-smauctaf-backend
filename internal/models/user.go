package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID           string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid();not null" json:"id"`
	PasswordHash string     `gorm:"not null;default:''" json:"-"`
	Role         string     `gorm:"default:'voter'" json:"role"`
	Name         string     `gorm:"not null" json:"name"`
	Email        *string    `gorm:"uniqueIndex" json:"email"`
	Number       *string    `gorm:"uniqueIndex" json:"number"`
	IDBatch      *string    `gorm:"type:uuid" json:"id_batch"`
	ActivatedAt  *time.Time `json:"activated_at"`

	Candidates []Candidate `gorm:"foreignKey:IDUser;references:ID" json:"candidates,omitempty"`

	Batch     *Batch         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:IDBatch" json:"batch"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (u *User) normalizeContacts() {
	if u.Email != nil && strings.TrimSpace(*u.Email) == "" {
		u.Email = nil
	}
	if u.Number != nil && strings.TrimSpace(*u.Number) == "" {
		u.Number = nil
	}
}

func (u *User) BeforeSave(tx *gorm.DB) (err error) {
	u.normalizeContacts()
	return nil
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.normalizeContacts()

	if u.ID == "" {
		u.ID = uuid.NewString()
	}

	// 1. Validasi relasi Batch berdasarkan Role
	if u.Role != "admin" && u.Role != "operator" && (u.IDBatch == nil || strings.TrimSpace(*u.IDBatch) == "") {
		return gorm.ErrInvalidData
	}
	if u.Role == "admin" || u.Role == "operator" {
		u.IDBatch = nil
	}

	// 2. Hash Password jika belum di-hash
	if len(u.PasswordHash) > 0 && !strings.HasPrefix(u.PasswordHash, "$2a$") && !strings.HasPrefix(u.PasswordHash, "$2b$") {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.PasswordHash), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.PasswordHash = string(hashedPassword)
	}
	return nil
}

func (u *User) IsActivated() bool {
	return u.ActivatedAt != nil
}

func (u *User) CheckPassword(plainPassword string) bool {
	if strings.TrimSpace(u.PasswordHash) == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plainPassword))
	return err == nil
}
