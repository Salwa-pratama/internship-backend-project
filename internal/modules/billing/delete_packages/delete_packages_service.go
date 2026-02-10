package delete_packages

import (
	"error"
	"gorm.io/gorm"
)

type DeletePackagesService interface {
	DeleteByKodeSKU(KodeSku string) error
}

type deletePackagesService struct {
	repo DeletePackagesRepository
}

func NewDeletePackagesService (repo DeletePackagesRepository) DeletePackagesService {
	return &deletePackagesService{
		repo: repo,
	}
}

func (s *deletePackagesService) DeleteByKodeSKU(kode_sku string) error {
	err := s.repo.DeleteByKodeSKU(KodeSku)
	if err != nil {
		//kalau tidak ditemukan, teruskan error not found
		if error.Is(err, gorm.ErrRecordNotFound) {
			// selain itu, teruskan apa adanya (db error, dll)
		}
		return err
	}
	return nil
}
