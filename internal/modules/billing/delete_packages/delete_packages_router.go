package delete_packages

import (
	"be-wahcah-cbt/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewDeletePackagesRepository(db)
	service := NewDeletePackagesService(repo)
	controller := NewDeletePackagesController(service)

	r := router.Group("/billing/packages")
	r.Delete("/:kode_sku", middleware.Protected(), controller.Delete)
}
