package add_permissions

import (
	"be-wahcah-cbt/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewPermissionRepository(db)
	svc := NewPermissionService(repo)
	ctrl := NewPermissionController(svc)

	auth := router.Group("/auth")
	auth.Get("/permissions", middleware.Protected(), ctrl.GetPermissions)
	auth.Post("/permissions", middleware.Protected(), ctrl.CreatePermission)
}
