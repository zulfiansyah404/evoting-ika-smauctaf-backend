package models

import (
	"time"

	"gorm.io/gorm"
)

type Batch struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"unique;not null" json:"name" binding:"required"`
	Number    uint		   	 `gorm:"not null" json:"number" binding:"required"` 
	Branch    string         `gorm:"not null;check:branch IN ('Deli Serdang', 'Sukoharjo')" json:"branch" binding:"required"`
	Users     []User         `gorm:"foreignKey:IDBatch" json:"users"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}