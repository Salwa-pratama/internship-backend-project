package login

import (
	"be-wahcah-cbt/internal/models"
	"errors"

	"gorm.io/gorm"
)

type Repository interface {
	FindByEmail(email string) (*models.User, error)
	CreateUser(user *models.User) error // Tambahan untuk seeding/register manual
	FindRole(userID uint) (*models.Role, error)

	// Repo Reset password
	FindByResetToken(token string) (*models.User, error)
	UpdatePassword(user *models.User) error

	// Session repository
	CreateSession(session *models.UserSession) (*models.UserSession, error)
	RevokeSessionByUserID(userID uint) error
	DeleteSessionByUserID(userID uint) error
	UpdateRefreshToken(oldHashedToken string, newHashedToken string, newExpiry int64,) error
	FindByRefreshToken(hashedToken string) (*models.UserSession, error)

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

func (r *repository) RevokeSessionByUserID(userID uint) error {
	return r.db.Model(&models.UserSession{}).
			Where("user_id = ? ", userID).
			Update("is_revoked", true).Error
}

func (r *repository) DeleteSessionByUserID(userID uint) error {
	return r.db.
		Unscoped().
		Where("user_id = ?", userID).
		Delete(&models.UserSession{}).Error
}

func (r *repository) UpdateRefreshToken(
	oldHashedToken string,
	newHashedToken string,
	newExpiry int64,
) error {
	result := r.db.Model(&models.UserSession{}).
		Where("refresh_token = ?", oldHashedToken).
		Updates(map[string]interface{}{
			"refresh_token": newHashedToken,
			"expires_at":    newExpiry,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("Session tidak ditemukan")
		}

		return nil
}

func (r *repository) FindByRefreshToken(hashedToken string) (*models.UserSession, error) {
	var session models.UserSession
	err := r.db.
		Where("refresh_token = ?", hashedToken).
		First(&session).Error

	if err != nil {
		return nil, err
	}

	return &session, nil
}
