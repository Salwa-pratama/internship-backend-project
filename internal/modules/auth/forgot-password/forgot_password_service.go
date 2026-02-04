package forgotpassword

import (
	"fmt"
	"log"
	"os"

	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/util"
)

type Service interface {
	ForgotPassword(email string)
}

type service struct {
	repo login.Repository
}

func NewForgotService(repo login.Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) ForgotPassword(email string) {
	user, err := s.repo.FindByEmail(email)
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
