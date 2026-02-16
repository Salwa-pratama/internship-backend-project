package add_institutions

import (
	"be-wahcah-cbt/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewInstitutionRepository(db)
	svc := NewInstitutionService(repo)
	ctrl := NewInstitutionController(svc)

	auth := router.Group("/auth")

	auth.Post("/add-institutions", middleware.Protected(), ctrl.Create)
}
