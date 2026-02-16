package add_institutions

import (
	"be-wahcah-cbt/internal/models"
)

type Service interface {
	CreateInstitution(req CreateInstitutionDTO, userID uint) error
}

type service struct {
	repo Repository
}

func NewInstitutionService(repo Repository) Service {
	return &service{repo}
}

func (s *service) CreateInstitution(req CreateInstitutionDTO, userID uint) error {

	// Handle Default Status
	status := req.Status
	if status == "" {
		status = "ACTIVE"
	}

	// Handle Default Logo (Jika controller mengirim string kosong)
	logo := req.Logo
	if logo == "" {
		logo = "default.png"
	}

	// Mapping ke Model
	institution := models.Institution{
		Name:     req.Name,
		Category: req.Category,
		Alamat:   req.Alamat,
		NomorWa:  req.NoWA,
		Status:   status,
		Logo:     logo, // Simpan nama filenya saja di DB
	}

	if err := s.repo.Create(&institution); err != nil {
		return err
	}
	return nil
}
