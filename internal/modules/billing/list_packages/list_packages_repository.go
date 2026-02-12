package list_packages

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)

type Repository interface {
	FindList(namaPaket, status string, limit, offset int) ([]models.Package, error)
	Count(namaPaket, status string) (int64, error)
	GetBySKU(kodeSKU string) (*models.Package, error)
	Update(kodeSKU string, pkg *models.Package) error
}

type repository struct {
	db *gorm.DB
}

func ListPackagesRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindList(namaPaket, status string, limit, offset int) ([]models.Package, error) {
	q := r.db.Model(&models.Package{})

	// filter nama_paket (LIKE)
	if namaPaket != "" {
		q = q.Where("nama_paket LIKE ?", "%"+namaPaket+"%")
	}

	// filter status (equal)
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var items []models.Package
	err := q.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error

	return items, err
}

func (r *repository) Count(namaPaket, status string) (int64, error) {
	q := r.db.Model(&models.Package{})

	if namaPaket != "" {
		q = q.Where("nama_paket LIKE ?", "%"+namaPaket+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	err := q.Count(&total).Error
	return total, err
}

func (r *repository) GetBySKU(kodeSKU string) (*models.Package, error) {
	var pkg models.Package
	err := r.db.Where("kode_sku = ?", kodeSKU).First(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *repository) Update(kodeSKU string, pkg *models.Package) error {
	return r.db.Model(&models.Package{}).Where("kode_sku = ?", kodeSKU).Updates(pkg).Error
}
