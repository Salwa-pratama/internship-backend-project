package config

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Helper function untuk mengubah int menjadi *int (Pointer)
// Taruh ini di file yang sama atau di utils
func intPtr(n int) *int {
	return &n
}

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
	roles := []login.Role{
		{RoleName: "Admin", SystemRoleName: "ADMIN"},
		{RoleName: "Chairman", SystemRoleName: "CHAIRMAN"},
		{RoleName: "Proktor", SystemRoleName: "PROKTOR"},
		{RoleName: "Student", SystemRoleName: "STUDENT"},
	}

	for _, role := range roles {
		if err := db.Where("system_role_name = ?", role.SystemRoleName).FirstOrCreate(&role).Error; err != nil {
			return err
		}
	}
	return nil
}

func SeedUsers(db *gorm.DB) error {
	log.Println("[Seeder] Seeding Institution & Users...")

	// 1. Pastikan ada minimal 1 Institusi
	institution := login.Institution{
		Name:     "SMA Wahidin Sudirohusodo",
		Category: "Sekolah Menengah Atas",
		Alamat:   "Jl. Raya Pendidikan No. 1",
		Status:   "Active",
	}

	if err := db.Where(login.Institution{Name: institution.Name}).FirstOrCreate(&institution).Error; err != nil {
		return err
	}

	// 2. Ambil semua roles untuk mapping
	var roles []login.Role
	if err := db.Find(&roles).Error; err != nil {
		return err
	}

	roleMap := make(map[string]uint)
	for _, r := range roles {
		roleMap[r.SystemRoleName] = r.ID
	}

	// 3. Data User dummy
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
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

		var user login.User

		// Cek User existence
		err := db.Where("email = ?", email).First(&user).Error
		if err == gorm.ErrRecordNotFound {
			user = login.User{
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
		} else if err != nil {
			return err
		}

		// 4. Pastikan Relasi Participant
		var participant login.Participant
		err = db.Where("user_id = ? AND institution_id = ?", user.ID, institution.ID).First(&participant).Error

		if err == gorm.ErrRecordNotFound {
			participant = login.Participant{
				UserID:        user.ID,
				InstitutionID: institution.ID,
				RoleID:        roleMap[d.RoleKey],
			}
			if err := db.Create(&participant).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func SeedPackages(db *gorm.DB) error {
	log.Println("[Seeder] Seeding Packages...")

	// Data Dummy Paket
	// PERHATIKAN: Kita menggunakan intPtr() untuk membungkus angka
	packagesData := []list_packages.Package{
		{
			KodeSku:          "PKG-TRIAL-001",
			NamaPaket:        "Paket Uji Coba",
			Harga:            intPtr(0), // Gunakan Helper
			KesempatanRemidi: intPtr(0), // Gunakan Helper
			Status:           true,
		},
		{
			KodeSku:          "PKG-BASIC-001",
			NamaPaket:        "Paket Reguler",
			Harga:            intPtr(50000),
			KesempatanRemidi: intPtr(1),
			Status:           true,
		},
		{
			KodeSku:          "PKG-PREM-001",
			NamaPaket:        "Paket Premium",
			Harga:            intPtr(100000),
			KesempatanRemidi: intPtr(3),
			Status:           true,
		},
		{
			KodeSku:          "PKG-CORP-001",
			NamaPaket:        "Paket Institusi",
			Harga:            intPtr(2500000),
			KesempatanRemidi: intPtr(99),
			Status:           true,
		},
		{
			KodeSku:          "PKG-OLD-001",
			NamaPaket:        "Paket Lama (Arsip)",
			Harga:            intPtr(10000),
			KesempatanRemidi: intPtr(0),
			Status:           false,
		},
	}

	for _, pkg := range packagesData {
		// Logika Idempotency
		// FirstOrCreate tidak selalu bekerja baik dengan Pointer untuk pengecekan nilai,
		// Tapi untuk KodeSku (String) aman.
		var exist list_packages.Package
		err := db.Where("kode_sku = ?", pkg.KodeSku).First(&exist).Error

		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&pkg).Error; err != nil {
				return fmt.Errorf("failed to create package %s: %w", pkg.KodeSku, err)
			}
		} else if err != nil {
			return fmt.Errorf("db error checking package %s: %w", pkg.KodeSku, err)
		}
		// Jika sudah ada, skip saja (atau update jika perlu logic update)
	}

	return nil
}
