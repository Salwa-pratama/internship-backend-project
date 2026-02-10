package delete_packages

import (
	"be-wahcah-cbt/internal/modules/billing/list_packages"

	"gorm.io/gorm"
)

type DeletePackagesRepository interface {
	DeleteByKodeSKU(KodeSku string) error
}

type deletePackagesRepository struct {
	db *gorm.DB
}

func  NewDeletePackagesRepository(db *gorm.DB) DeletePackagesRepository {
	return &deletePackagesRepository{
		db: db,
	}
}

func (r *deletePackagesRepository) DeleteByKodeSKU(KodeSku string) error {
	result := r.db.
	Where("kode_sku = ?", KodeSku).
	Delete(&list_packages.Package{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
