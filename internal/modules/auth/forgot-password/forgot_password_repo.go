package forgotpassword

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"gorm.io/gorm"
)

type Repository interface {
	FindUserByEmail(email string) (*login.User, error)
	SaveResetToken(reset *PasswordReset) error
}

type repo struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) FindUserByEmail(email string) (*login.User, error) {
	var user login.User

	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repo) SaveResetToken(reset *PasswordReset) error {
	return r.db.Create(reset).Error
}
