package add_packages

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)


type Repository interface {
	CreatePackage(p *models.Package) (*models.Package, error)
}


type repository struct {
	db *gorm.DB
}

func NewAddPackagesRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreatePackage(p *models.Package) (*models.Package, error) {
	if err := r.db.Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}
