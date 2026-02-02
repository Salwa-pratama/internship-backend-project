package login

import (
	"gorm.io/gorm"
)

type Repository interface {
	FindByEmail(email string) (*User, error)
	CreateUser(user *User) error // Tambahan untuk seeding/register manual
	FindRole(userID uint) (*Role, error)
}

type repository struct {
	db *gorm.DB
}

func NewLoginRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) FindByEmail(email string) (*User, error) {
	var user User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *repository) FindRole(userId uint) (*Role, error) {
	var participant Participant
	err := r.db.Preload("Role").Where("user_id = ?", userId).First(&participant).Error
	if err != nil {
		return  nil, err
	}
	return  &participant.Role, nil
}



func (r *repository) CreateUser(user *User) error {
	return r.db.Create(user).Error
}
