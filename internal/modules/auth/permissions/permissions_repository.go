package permissions

import (
	"be-wahcah-cbt/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	FindPermissions(limit int, search string) ([]models.Permission, int64, error)
	CreatePermission(roleID uint, permission string) error
}

type repository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) Repository {
	return &repository{db}
}

/* ===== GET ===== */
func (r *repository) FindPermissions(limit int, search string) ([]models.Permission, int64, error) {
	var permissions []models.Permission
	var total int64

	query := r.db.Model(&models.Permission{}).
		Joins("JOIN roles ON roles.id = permissions.role_id")

	if search != "" {
		query = query.Where(
			"roles.role_name LIKE ? OR permissions.permission LIKE ?",
			"%"+search+"%",
			"%"+search+"%",
		)
	}

	query.Count(&total)

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.
		Preload("Role").
		Find(&permissions).Error

	return permissions, total, err
}

/* ===== POST ===== */
func (r *repository) CreatePermission(roleID uint, permission string) error {
	data := models.Permission{
		RoleID:     roleID,
		Permission: permission,
	}

	return r.db.Create(&data).Error
}
