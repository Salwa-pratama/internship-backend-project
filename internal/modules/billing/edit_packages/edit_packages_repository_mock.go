package edit_packages

import (
	"gorm.io/gorm"
)

// PackageInfo adalah "kontrak" data yang Anda butuhkan.
// Nanti kalau model teman Anda sudah jadi, tinggal di-mapping.
type PackageInfo struct {
	KodeSKU string
	Nama    string
	Harga   int
}

type Repository interface {
	Update(kodeSKU string, pkg *UpdatePackageRequest) error
	GetBySKU(kodeSKU string) (*PackageInfo, error)
}

type repository struct {
	db *gorm.DB
}

func NewEditPackagesRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (m *repository) Update(kodeSKU string, pkg *UpdatePackageRequest) error {
	return nil
}

func (m *repository) GetBySKU(kodeSKU string) (*PackageInfo, error) {
	// Gunakan struct lokal Anda
	return &PackageInfo{
		KodeSKU: kodeSKU,
		Nama:    "Paket Mocking",
		Harga:   100000,
	}, nil
}
