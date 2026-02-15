package models

import "gorm.io/gorm"

// User_Roles
type Role struct {
	gorm.Model
	RoleName       string `gorm:"type:varchar(25);not null"`
	SystemRoleName string `gorm:"type:varchar(25);not null"`

	Permissions  []Permission  `gorm:"foreignKey:RoleID"`
	Participants []Participant `gorm:"foreignKey:RoleID"`
}
