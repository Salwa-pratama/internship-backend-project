package migrations

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)

func Migration001(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.Role{},
		&models.Permission{},
		&models.Institution{},
		&models.User{},
		&models.Participant{},
		&models.Package{},
		&models.UserSession{},
	)

	return err
}
