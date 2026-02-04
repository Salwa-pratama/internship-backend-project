package stats_packages

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitStatsRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewStatsRepository(db)
	service := NewService(repo)
	controller := NewStatsPackagesController(service)

	billing := router.Group("/billing")
	packages := billing.Group("/packages")

	packages.Get("/stats", controller.GetStats)
}
