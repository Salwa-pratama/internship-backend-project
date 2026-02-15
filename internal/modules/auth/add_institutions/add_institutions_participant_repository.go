package add_institutions

import "gorm.io/gorm"

type ParticipantRepository interface {
	Create(tx *gorm.DB, participant *Participant) error
}

type participantRepository struct {
	db *gorm.DB
}

func NewParticipantRepository(db *gorm.DB) ParticipantRepository {
	return &participantRepository{db: db}
}

func (r *participantRepository) Create(tx *gorm.DB, participant *Participant) error {
	return tx.Create(participant).Error
}
