package edit_packages

import (
	"be-wahcah-cbt/internal/middleware"
	"be-wahcah-cbt/internal/modules/billing/list_packages"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// InitRoutes initializes package routes
func InitRoutes(api fiber.Router, db *gorm.DB) {
	repo := list_packages.ListPackagesRepository(db)
	service := NewEditPackagesService(repo)
	controller := NewEditPackagesController(service)

	billing := api.Group("/billing")

	// PUT /billing/packages/{kode_sku}
	billing.Put("/packages/:kode_sku", middleware.Protected(), controller.UpdatePackage)
}
