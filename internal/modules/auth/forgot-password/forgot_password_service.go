package forgotpassword

import (
	"fmt"
	"log"
	"os"

	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/util"

	"gorm.io/gorm"
)

type Service interface {
	ForgotPassword(email string)
}

type service struct {
	db *gorm.DB
}

func NewForgotService(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) ForgotPassword(email string) {
	var user login.User

	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return
	}

	token := util.GenerateUUID()

	resetLink := fmt.Sprintf(
		"%s/reset-password?token=%s",
		os.Getenv("FRONTEND_URL"),
		token,
	)

	if err := util.SendResetPassword(user.Email, resetLink); err != nil {
		log.Println("SMTP ERROR:", err)
	} else {
		log.Println("SMTP SUCCESS: email sent to", user.Email)
	}

}
