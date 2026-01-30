package packages

import (
	"be-wahcah-cbt/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewPackagesRepository(db)
	svc := NewPackagesService(repo)
	ctrl := NewPackagesController(svc)

	billing := router.Group("/billing")
	packages := billing.Group("/packages")

	// ✅ proteksi pakai JWT middleware existing
	packages.Get("/", middleware.Protected(), ctrl.GetPackages)
}
