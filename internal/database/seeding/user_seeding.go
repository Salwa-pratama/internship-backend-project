package seeding

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Data seed user untuk testing sistem
func SeedUsers(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {

		// Hasing password
		hash, err := bcrypt.GenerateFromPassword([]byte("julianto123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		var user login.User
		if err := tx.
			Where("email = ?", "julianto@gmail.com").
			Assign(login.User{
				FirstName: "Julianto",
				LastName:  "nugroho",
				Username:  "julianto",
				Password:  string(hash),
				IsActive:  1,
			}).
			FirstOrCreate(&user).Error; err != nil {
			return err
		}

		var institution login.Institution
		if err := tx.
			Where("name = ?", "SMPN 1 PACE").
			Assign(login.Institution{
				Category: "Pendidikan Sekolah",
				Alamat:   "Pace Nganjuk",
				Logo:     "Belum di set",
				NomorWa:  "0812345678",
				Status:   "offline",
			}).
			FirstOrCreate(&institution).Error; err != nil {
			return err
		}

		return tx.
			Where(login.Participant{
				UserID:        user.ID,
				InstitutionID: institution.ID,
			}).
			FirstOrCreate(&login.Participant{
				UserID:        user.ID,
				InstitutionID: institution.ID,
				RoleID:        2,
			}).Error
	})
}
