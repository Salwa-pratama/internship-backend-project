package add_packages

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"be-wahcah-cbt/internal/middleware"
	//"be-wahcah-cbt/internal/modules/billing/list_packages"
)


func InitPaketRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewAddPackagesRepository(db)
	svc := NewAddPackagesService(repo)
	ctrl := NewAddPackagesController(svc)


	billing := router.Group("/billing", middleware.Protected())
	billing.Post("/add_packages", ctrl.AddPackages)
}
