package reset_password

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/util"
	"errors"
	"time"
)

type Service interface {
	ResetPassword(req ResetPasswordRequest) error
}

type service struct {
	repo login.Repository
}

func NewResetService(repo login.Repository) Service {
	return &service{repo}
}

func (s *service) ResetPassword(req ResetPasswordRequest) error {
	// Cari user berdasarkan token
	user, err := s.repo.FindByResetToken(req.Token)
	if err != nil {
		return errors.New("token tidak valid")
	}

	// Hash password baru
	hashed, err := util.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("gagal hash password")
	}

	// Timestamp reset password 
	now := time.Now().Format(time.RFC3339)

	// Update password + hapus token + simpan waktu reset
	user.Password = hashed
	user.PasswordResetToken = nil
	user.PasswordResetTokenAt = &now

	// Simpan ke DB
	return s.repo.UpdatePassword(user)
}
