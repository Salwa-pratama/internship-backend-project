package forgotpassword

import (
	"fmt"
	"time"

	"be-wahcah-cbt/internal/util"
)

type Service interface {
	ForgotPassword(email string)
}

type service struct {
	repo        Repository
	frontendURL string
}

func NewService(repo Repository, frontendURL string) Service {
	return &service{repo: repo, frontendURL: frontendURL}
}

func (s *service) ForgotPassword(email string) {
	user, err := s.repo.FindUserByEmail(email)
	if err != nil || user == nil {
		return // silent exit
	}

	token := util.GenerateRandomToken()
	tokenHash := util.HashToken(token)

	reset := &PasswordReset{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiredAt: time.Now().Add(15 * time.Minute),
	}

	_ = s.repo.SaveResetToken(reset)

	link := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, token)
	util.SendResetPassword(user.Email, link)
}
