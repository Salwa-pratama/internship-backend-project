package delete_packages

import (
	"be-wahcah-cbt/internal/models"
	"errors"

	"gorm.io/gorm"
)

type DeletePackagesRepository interface {
	DeleteByKodeSKU(kodeSku string) error
}

type deletePackagesRepository struct {
	db *gorm.DB
}

func NewDeletePackagesRepository(db *gorm.DB) DeletePackagesRepository {
	return &deletePackagesRepository{
		db: db,
	}
}

func (r *deletePackagesRepository) DeleteByKodeSKU(kodeSku string) error {

	// 1️⃣ Cari dulu datanya
	var pkg models.Package

	err := r.db.
		Where("kode_sku = ?", kodeSku).
		First(&pkg).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	// 2️⃣ Soft Delete (default GORM)
	if err := r.db.Delete(&pkg).Error; err != nil {
		return err
	}

	return nil
}
