package edit_packages

import (
	"be-wahcah-cbt/internal/middleware"
	"be-wahcah-cbt/internal/modules/billing/list_packages"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// InitRoutes initializes package routes
func InitRoutes(api fiber.Router, db *gorm.DB) {
	// Wire up dependencies
	repo := list_packages.ListPackagesRepository(db)
	service := NewEditPackageService(repo)
	controller := NewEditPackagesController(service)

	billing := api.Group("/billing")

	// TODO: Add middleware.Protected() when auth is implemented
	billing.Put("/packages/:id", middleware.Protected(), controller.UpdatePackage)
}
