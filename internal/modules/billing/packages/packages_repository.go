package packages

import "gorm.io/gorm"

type Repository interface {
	FindAll() ([]Package, error)
}

type repository struct {
	db *gorm.DB
}
func NewPackagesRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}
func (r *repository) FindAll() ([]Package, error) {
	var items []Package
	err := r.db.Order("nama_paket ASC").Find(&items).Error
	return  items, err
}
