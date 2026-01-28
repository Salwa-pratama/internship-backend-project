package forgotpassword

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	"time"
)

type PasswordReset struct {
	ID        uint       `gorm:"primaryKey"`
	UserID    uint       `gorm:"not null"`
	User      login.User `gorm:"foreignKey:UserID"`
	TokenHash string     `gorm:"not null"`
	ExpiredAt time.Time  `gorm:"not null"`
	CreatedAt time.Time
}
