package add_institutions

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)

// Repository interface mendefinisikan kontrak method yang tersedia
type Repository interface {
	Create(institution *models.Institution) error
}

// repository struct menyimpan koneksi database
type repository struct {
	db *gorm.DB
}

// NewInstitutionRepository adalah constructor untuk menginisialisasi repository
func NewInstitutionRepository(db *gorm.DB) Repository {
	return &repository{db}
}

// Create berfungsi untuk menyimpan data institution baru ke database
func (r *repository) Create(institution *models.Institution) error {
	// gorm.Model akan otomatis mengisi CreatedAt
	// Field ID juga akan terisi otomatis ke variable 'institution' setelah berhasil disimpan
	return r.db.Create(institution).Error
}
