package config

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAll(db *gorm.DB) error {
	if err := SeedRoles(db); err != nil {
		return err
	}
	if err := SeedUsers(db); err != nil {
		return err
	}
	return nil
}

func SeedRoles(db *gorm.DB) error {
	roles := []login.Role{
		{RoleName: "Admin", SystemRoleName: "ADMIN"},
		{RoleName: "Chairman", SystemRoleName: "CHAIRMAN"},
		{RoleName: "Proktor", SystemRoleName: "PROKTOR"},
		{RoleName: "Student", SystemRoleName: "STUDENT"},
	}

	for _, role := range roles {
		var existing login.Role
		err := db.Where("system_role_name = ?", role.SystemRoleName).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			db.Create(&role)
		}
	}
	return nil
}

func SeedUsers(db *gorm.DB) error {
	// 1. Pastikan ada minimal 1 Institusi
	institution := login.Institution{
		Name:     "SMA Wahidin Sudirohusodo",
		Category: "Sekolah Menengah Atas",
		Alamat:   "Jl. Raya Pendidikan No. 1",
		Status:   "Active",
	}
	db.FirstOrCreate(&institution, login.Institution{Name: institution.Name})

	// 2. Ambil semua roles untuk mapping
	var roles []login.Role
	db.Find(&roles)
	roleMap := make(map[string]uint)
	for _, r := range roles {
		roleMap[r.SystemRoleName] = r.ID
	}

	// 3. Data User dummy
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	usersData := []struct {
		FirstName string
		LastName  string
		RoleKey   string
	}{
		{"Budi", "Admin", "ADMIN"},
		{"Ani", "Chairman", "CHAIRMAN"},
		{"Siti", "Proktor", "PROKTOR"},
		{"Joko", "Student", "STUDENT"},
		{"Rina", "Student", "STUDENT"},
		{"Andi", "Student", "STUDENT"},
		{"Dewi", "Student", "STUDENT"},
		{"Eko", "Student", "STUDENT"},
		{"Maya", "Student", "STUDENT"},
		{"Rudi", "Student", "STUDENT"},
	}

	for i, d := range usersData {
		username := fmt.Sprintf("%s%d", d.FirstName, i+1)
		email := fmt.Sprintf("%s@example.com", username)

		user := login.User{
			FirstName: d.FirstName,
			LastName:  d.LastName,
			Email:     email,
			Username:  username,
			Password:  string(hashedPassword),
			IsActive:  1,
		}

		// Check if user already exists
		var existingUser login.User
		if err := db.Where("email = ?", email).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
			// Create User
			if err := db.Create(&user).Error; err != nil {
				return err
			}

			// Create Participant (Relasi User - Institution - Role)
			participant := login.Participant{
				UserID:        user.ID,
				InstitutionID: institution.ID,
				RoleID:        roleMap[d.RoleKey],
			}
			db.Create(&participant)
		}
	}

	return nil
}
