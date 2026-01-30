package router

import (
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/edit_packages"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	app.Use(logger.New())

	api := app.Group("/api")

	// Initialize package routes
	edit_packages.InitRoutes(api, db)

	// Initialize login routes
	login.InitRoutes(api, db)
}
