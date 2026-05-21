package model

import (
	"time"
)

type UserRole string

const (
	RoleTechnician UserRole = "technician"
	RoleAdmin      UserRole = "admin"
)

type User struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     string    `gorm:"uniqueIndex;size:64;not null" json:"user_id"`
	NFCID      string    `gorm:"uniqueIndex;size:128;not null" json:"nfc_id"`
	Name       string    `gorm:"size:64;not null" json:"name"`
	Role       UserRole  `gorm:"size:32;not null" json:"role"`
	Department string    `gorm:"size:128" json:"department"`
	Phone      string    `gorm:"size:32" json:"phone"`
	IsActive   bool      `gorm:"default:true;not null" json:"is_active"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt  time.Time `gorm:"not null" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
