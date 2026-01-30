package edit_packages

import "gorm.io/gorm"

// Repository defines the interface for package data access
type Repository interface {
	UpdatePackage(kodeSKU string, pkg *Package) error
}

// repository is the private implementation of Repository
type repository struct {
	db *gorm.DB
}

// NewEditPackageRepository creates a new package repository instance
func NewEditPackageRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// UpdatePackage updates a package by kode_sku
func (r *repository) UpdatePackage(kodeSKU string, pkg *Package) error {
	// Dummy implementation - just return success
	return nil
}
