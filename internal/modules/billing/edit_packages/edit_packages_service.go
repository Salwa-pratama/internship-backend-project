package edit_packages

// Service defines the interface for package business logic
type Service interface {
	UpdatePackage(kodeSKU string, req UpdatePackageRequest) error
}

// service is the private implementation of Service
type service struct {
	repo Repository
}

// NewPackageService creates a new package service instance
func NewEditPackageService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) UpdatePackage(kodeSKU string, req UpdatePackageRequest) error {
	// 1. Cek apakah data ada (opsional, tapi bagus untuk validasi)
	_, err := s.repo.GetBySKU(kodeSKU)
	if err != nil {
		return err // Bisa dikembalikan sebagai ErrNotFound
	}

	// 2. Kirim ke Repo untuk update
	return s.repo.Update(kodeSKU, &req)
}
