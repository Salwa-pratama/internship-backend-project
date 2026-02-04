package router

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	stats_packages "be-wahcah-cbt/internal/modules/billing/stats_packages"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	app.Use(logger.New())

	api := app.Group("/api")

	login.InitRoutes(api, db)
	stats_packages.InitStatsRoutes(api, db)
}
