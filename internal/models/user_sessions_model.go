package models

import "gorm.io/gorm"

type UserSession struct {
	gorm.Model
	UserID       uint   `gorm:"not null;index"`
	RefreshToken string `gorm:"type:varchar(255);not null;index"` // Simpan Hash-nya
	UserAgent    string `gorm:"type:varchar(255)"`                // Info device (Chrome/Android)
	IpAddress    string `gorm:"type:varchar(50)"`
	ExpiresAt    int64  `gorm:"not null"`
	IsRevoked    bool   `gorm:"default:false"`

	// Relation back to User
	User User `gorm:"foreignKey:UserID"`
}
