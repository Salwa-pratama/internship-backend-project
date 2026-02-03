package list_packages

import (
	"be-wahcah-cbt/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	// wiring repo -> service -> controller
	repo := ListPackagesRepository(db)
	svc := ListPackagesService(repo)
	ctrl := ListPackagesController(svc)

	// ✅ satu group langsung ke full path
	r := router.Group("/billing/list_packages")

	// GET /api/billing/packages?page=&limit=&nama_paket=&status=
	r.Get("/", middleware.Protected(), ctrl.GetList)
}
