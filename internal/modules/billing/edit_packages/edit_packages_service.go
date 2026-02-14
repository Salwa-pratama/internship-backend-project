package edit_packages

import (
	"be-wahcah-cbt/internal/models"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
)

// Service defines the interface for package business logic
type Service interface {
	UpdatePackage(kodeSKU string, req UpdatePackageRequest) error
}

// service is the private implementation of Service
type service struct {
	repo list_packages.Repository
}

// NewEditPackageService creates a new package service instance
func NewEditPackagesService(repo list_packages.Repository) Service {
	return &service{repo: repo}
}

func (s *service) UpdatePackage(kodeSKU string, req UpdatePackageRequest) error {
	// 1. Cek apakah data ada
	_, err := s.repo.GetBySKU(kodeSKU)
	if err != nil {
		return err
	}

	// 2. Mapping status int (0/1) -> bool
	statusBool := req.Status == 1

	// 3. Mapping DTO -> model
	harga := req.Harga
	remidi := req.KesempatanRemidi

	pkg := &models.Package{
		NamaPaket:        req.NamaPaket,
		Harga:            &harga,
		KesempatanRemidi: &remidi,
		Status:           statusBool,
	}

	// 4. Update berdasarkan kode_sku
	return s.repo.Update(kodeSKU, pkg)
}
