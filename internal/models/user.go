package models

import "gorm.io/gorm"

// User Model
type User struct {
	gorm.Model
	FirstName            string  `gorm:"type:varchar(20);not null"`
	LastName             string  `gorm:"type:varchar(20);not null"`
	Email                string  `gorm:"unique;type:varchar(100);not null"`
	Username             string  `gorm:"type:varchar(20);not null"`
	Password             string  `gorm:"type:varchar(255);not null"`
	IsActive             int     `gorm:"type:tinyint(1);default:1"`
	PasswordResetToken   *string `gorm:"type:longtext;"`
	PasswordResetTokenAt *string `gorm:"type:varchar(20);"`

	// Relations ke table partisipan
	Participants []Participant `gorm:"foreignKey:UserID"`

	Sessions     []UserSession `gorm:"foreignKey:UserID"`
}
