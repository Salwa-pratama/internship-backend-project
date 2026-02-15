package add_institutions

import "gorm.io/gorm"

type Repository interface {
	Create(tx *gorm.DB, institution *Institution) error
	FindByName(tx *gorm.DB, name string) (*Institution, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(tx *gorm.DB, institution *Institution) error {
	return tx.Create(institution).Error
}

func (r *repository) FindByName(tx *gorm.DB, name string) (*Institution, error) {
	var inst Institution
	err := tx.Where("name = ?", name).First(&inst).Error
	if err != nil {
		return nil, err
	}
	return &inst, nil
}
