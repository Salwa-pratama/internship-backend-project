package add_institutions

import (
	"errors"

	"gorm.io/gorm"
)

type Service interface {
	CreateInstitution(input CreateInstitutionDTO, userID uint) error
}

type service struct {
	db              *gorm.DB
	institutionRepo Repository
	participantRepo ParticipantRepository
	roleRepo        RoleRepository
}

func NewService(
	db *gorm.DB,
	institutionRepo Repository,
	participantRepo ParticipantRepository,
	roleRepo RoleRepository,
) Service {
	return &service{
		db:              db,
		institutionRepo: institutionRepo,
		participantRepo: participantRepo,
		roleRepo:        roleRepo,
	}
}

func (s *service) CreateInstitution(input CreateInstitutionDTO, userID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {

		// 1. Create institution
		institution := Institution{
			Name:     input.Name,
			Category: input.Category,
			Alamat:   input.Alamat,
			NoWA:     input.NoWA,
		}

		if err := s.institutionRepo.Create(tx, &institution); err != nil {
			return err
		}

		// 2. Ambil role CHAIRMAN (system role)
		role, err := s.roleRepo.FindBySystemName(tx, "CHAIRMAN")
		if err != nil {
			return errors.New("role CHAIRMAN not found, please seed roles first")
		}

		// 3. Jadikan user sebagai chairman di institusi ini
		participant := Participant{
			UserID:        userID,
			InstitutionID: institution.ID,
			RoleID:        role.ID,
		}

		if err := s.participantRepo.Create(tx, &participant); err != nil {
			return err
		}

		return nil
	})
}
