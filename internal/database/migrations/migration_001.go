package migrations

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"gorm.io/gorm"
)

func Migration001(db *gorm.DB) {
	db.AutoMigrate(
		&login.Role{},
		&login.Permission{},
		&login.Institution{},
		&login.User{},
		&login.Participant{},
		&login.Package{},
	)
}

