package seeding

import (
	"be-wahcah-cbt/internal/models"

	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedAll menjalankan semua seeder dalam satu transaksi database.
func SeedAll(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		log.Println("[Seeder] Starting seeding process...")

		if err := SeedRoles(tx); err != nil {
			return fmt.Errorf("failed to seed roles: %w", err)
		}

		if err := SeedUsers(tx); err != nil {
			return fmt.Errorf("failed to seed users: %w", err)
		}

		if err := SeedPackages(tx); err != nil {
			return fmt.Errorf("failed to seed packages: %w", err)
		}

		log.Println("[Seeder] All data seeded successfully!")
		return nil
	})
}

func SeedRoles(db *gorm.DB) error {
	log.Println("[Seeder] Seeding Roles...")

	roles := []models.Role{
		{RoleName: "Admin", SystemRoleName: "ADMIN"},
		{RoleName: "Chairman", SystemRoleName: "CHAIRMAN"},
		{RoleName: "Proktor", SystemRoleName: "PROKTOR"},
		{RoleName: "Student", SystemRoleName: "STUDENT"},
	}

	for _, role := range roles {
		if err := db.
			Where("system_role_name = ?", role.SystemRoleName).
			FirstOrCreate(&role).Error; err != nil {
			return err
		}
	}

	return nil
}

func SeedUsers(db *gorm.DB) error {
	log.Println("[Seeder] Seeding Institution & Users...")

	// 1. Pastikan ada minimal 1 Institusi
	institution := models.Institution{
		Name:     "SMA Wahidin Sudirohusodo",
		Category: "Sekolah Menengah Atas",
		Alamat:   "Jl. Raya Pendidikan No. 1",
		Status:   "Active",
	}

	if err := db.
		Where("name = ?", institution.Name).
		FirstOrCreate(&institution).Error; err != nil {
		return err
	}

	// 2. Ambil semua roles untuk mapping
	var roles []models.Role
	if err := db.Find(&roles).Error; err != nil {
		return err
	}

	roleMap := make(map[string]uint)
	for _, r := range roles {
		roleMap[r.SystemRoleName] = r.ID
	}

	// 3. Data User dummy
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte("password123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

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

		var user models.User
		err := db.Where("email = ?", email).First(&user).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				user = models.User{
					FirstName: d.FirstName,
					LastName:  d.LastName,
					Email:     email,
					Username:  username,
					Password:  string(hashedPassword),
					IsActive:  1,
				}

				if err := db.Create(&user).Error; err != nil {
					return err
				}

				log.Printf("   -> Created user: %s (%s)\n", user.Username, d.RoleKey)
			} else {
				return err
			}
		}

		// 4. Pastikan Relasi Participant (User - Institution - Role)
		var participant models.Participant
		err = db.
			Where("user_id = ? AND institution_id = ?", user.ID, institution.ID).
			First(&participant).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				participant = models.Participant{
					UserID:        user.ID,
					InstitutionID: institution.ID,
					RoleID:        roleMap[d.RoleKey],
				}

				if err := db.Create(&participant).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
	}

	return nil
}

func SeedPackages(db *gorm.DB) error {
	log.Println("[Seeder] Seeding Packages...")

	// Data Dummy Paket
	packagesData := []models.Package{
		{
			KodeSku:          "PKG-TRIAL-001",
			NamaPaket:        "Paket Uji Coba",
			Harga:            0,
			KesempatanRemidi: 0,
			Status:           true, // Boolean TRUE
		},
		{
			KodeSku:          "PKG-BASIC-001",
			NamaPaket:        "Paket Reguler",
			Harga:            50000,
			KesempatanRemidi: 1,
			Status:           true, // Boolean TRUE
		},
		{
			KodeSku:          "PKG-PREM-001",
			NamaPaket:        "Paket Premium",
			Harga:            100000,
			KesempatanRemidi: 3,
			Status:           true, // Boolean TRUE
		},
		{
			KodeSku:          "PKG-CORP-001",
			NamaPaket:        "Paket Institusi",
			Harga:            2500000,
			KesempatanRemidi: 99,
			Status:           true, // Boolean TRUE
		},
		// Contoh paket non-aktif
		{
			KodeSku:          "PKG-OLD-001",
			NamaPaket:        "Paket Lama (Arsip)",
			Harga:            10000,
			KesempatanRemidi: 0,
			Status:           false, // Boolean FALSE (Non-Aktif)
		},
	}

	for _, pkg := range packagesData {
		// Logika Idempotency berdasarkan KodeSku
		if err := db.Where("kode_sku = ?", pkg.KodeSku).FirstOrCreate(&pkg).Error; err != nil {
			return fmt.Errorf("failed to process package %s: %w", pkg.KodeSku, err)
		}
	}

	return nil
}
