package models

import "gorm.io/gorm"

// Permision model
type Permission struct {
	gorm.Model
	RoleID     uint
	Permission string `gorm:"type:varchar(50);not null"`

	// Relasi model milik role
	Role Role `gorm:"constraint:OnDelete:CASCADE"`
}
