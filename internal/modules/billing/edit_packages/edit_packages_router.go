package edit_packages

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// InitRoutes initializes package routes
func InitRoutes(api fiber.Router, db *gorm.DB) {
	// Wire up dependencies
	repo := NewEditPackageRepository(db)
	service := NewEditPackageService(repo)
	controller := NewEditPackageController(service)

	// Create billing group
	billing := api.Group("/billing")

	// Register routes
	billing.Put("/packages/:id", controller.UpdatePackage)

	// TODO: Add middleware.Protected() when auth is implemented
	// billing.Put("/packages/:id", middleware.Protected(), controller.UpdatePackage)
}
