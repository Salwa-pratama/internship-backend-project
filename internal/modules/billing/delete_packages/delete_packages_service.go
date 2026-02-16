package delete_packages

type DeletePackagesService interface {
	DeleteByKodeSKU(kodeSku string) error
}

type deletePackagesService struct {
	repo DeletePackagesRepository
}

func NewDeletePackagesService(repo DeletePackagesRepository) DeletePackagesService {
	return &deletePackagesService{
		repo: repo,
	}
}

func (s *deletePackagesService) DeleteByKodeSKU(kodeSku string) error {
	return s.repo.DeleteByKodeSKU(kodeSku)
}
