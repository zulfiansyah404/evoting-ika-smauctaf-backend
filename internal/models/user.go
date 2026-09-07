package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	PasswordHash string `gorm:"not null" json:"password" binding:"required"`
	Role         string `gorm:"default:'voter'" json:"role"`
	Name         string `gorm:"not null" json:"name" binding:"required"`
	Email        string `gorm:"unique" json:"email" binding:"required"`
	Number       string `gorm:"unique" json:"number"`
	IDBatch      *uint  `json:"id_batch"`

	Candidates []Candidate `gorm:"foreignKey:IDUser;references:ID" json:"candidates,omitempty"`

	Batch     *Batch         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;foreignKey:IDBatch" json:"batch"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	// 1. Validasi relasi Batch berdasarkan Role
	if u.Role != "admin" && (u.IDBatch == nil || *u.IDBatch == 0) {
		return gorm.ErrInvalidData // Atau error custom kustom Anda
	}
	if u.Role == "admin" {
		u.IDBatch = nil // Paksa set nil jika admin
	}

	// 2. Hash Password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedPassword)
	return nil
}

func (u *User) CheckPassword(plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plainPassword))
	return err == nil
}
