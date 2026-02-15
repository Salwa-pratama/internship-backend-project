package add_institutions

import "gorm.io/gorm"

type RoleRepository interface {
	FindBySystemName(tx *gorm.DB, systemName string) (*Role, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}


func (r *roleRepository) FindBySystemName(tx *gorm.DB, systemName string) (*Role, error) {
	var role Role

	err := tx.
		Where("system_role_name = ?", systemName).
		First(&role).Error

	if err != nil {
		return nil, err
	}

	return &role, nil
}
