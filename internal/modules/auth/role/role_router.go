package role

import (
	"be-wahcah-cbt/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoleRouter(r fiber.Router, db *gorm.DB) {
	repo := NewRoleRepository(db)
	service := NewRoleService(repo)
	controller := NewRoleController(service)

	auth := r.Group("/auth")
	auth.Get("/roles", middleware.Protected(), controller.GetRoles)
}
