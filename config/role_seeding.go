package config

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"gorm.io/gorm"
)

// Keperluan untuk seeding data role
func SeedRoles(db *gorm.DB) error {
	roles := []login.Role{
		{RoleName: "Admin",    SystemRoleName: "ADMIN"},
		{RoleName: "Chairman", SystemRoleName: "CHAIRMAN"},
		{RoleName: "Proktor",  SystemRoleName: "PROKTOR"},
		{RoleName: "Student",  SystemRoleName: "STUDENT"},
	}

	for _, role := range roles {
		var existing login.Role
		err := db.Where("system_role_name = ?", role.SystemRoleName).
			First(&existing).Error

		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&role).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
