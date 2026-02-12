package role

import (
	"be-wahcah-cbt/internal/models"

	"gorm.io/gorm"
)

type RoleRepository interface {
	FindAll(search string, limit, offset int) ([]RoleListDTO, int64, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindAll(search string, limit, offset int) ([]RoleListDTO, int64, error) {
	var roles []RoleListDTO
	var totalItems int64

	query := r.db.Model(&models.Role{})

	if search != "" {
		query = query.Where(
			"role_name LIKE ? OR system_role_name LIKE ?",
			"%"+search+"%",
			"%"+search+"%",
		)
	}

	// count total data
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// get paginated data
	if err := query.
		Select("id", "role_name", "system_role_name").
		Limit(limit).
		Offset(offset).
		Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, totalItems, nil
}
