package login

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)

type Repository interface {
	FindByEmail(email string) (*models.User, error)
	CreateUser(user *models.User) error // Tambahan untuk seeding/register manual
	FindRole(userID uint) (*models.Role, error)

	// Repo Reset password
	FindByResetToken(token string) (*models.User, error)
	UpdatePassword(user *models.User) error

	CreateSession(session *models.UserSession) (*models.UserSession, error)
}

type repository struct {
	db *gorm.DB
}

func NewLoginRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *repository) FindRole(userId uint) (*models.Role, error) {
	var participant models.Participant
	err := r.db.Preload("Role").Where("user_id = ?", userId).First(&participant).Error
	if err != nil {
		return nil, err
	}
	return &participant.Role, nil
}

func (r *repository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

// Repo Update password
func (r *repository) FindByResetToken(token string) (*models.User, error) {
	var user models.User
	err := r.db.
		Where("password_reset_token = ?", token).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repository) UpdatePassword(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *repository) CreateSession(session *models.UserSession) (*models.UserSession, error) {
	if err := r.db.Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}
