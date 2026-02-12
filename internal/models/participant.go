package models

import "gorm.io/gorm"

// model participant
type Participant struct {
	gorm.Model
	UserID        uint
	InstitutionID uint
	RoleID        uint
	// relasi ke usr institusi dan role
	User        User        `gorm:"constraint:OnDelete:CASCADE"`
	Institution Institution `gorm:"constraint:OnDelete:CASCADE"`
	Role        Role        `gorm:"constraint:OnDelete:RESTRICT"`
}
