package router

import (
	forgotpassword "be-wahcah-cbt/internal/modules/auth/forgot-password"
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/add_packages"
	"be-wahcah-cbt/internal/modules/auth/reset_password"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	app.Use(logger.New())

	api := app.Group("/api")

	// Panggil Resepsionis Login
	login.InitRoutes(api, db)
	

	// Reset Password
	reset_password.InitRoutes(api, db)

	forgotpassword.InitRoutes(api, db)
	// Reset Password
	reset_password.InitRoutes(api, db)
	list_packages.InitRoutes(api, db)
	add_packages.InitPaketRoutes(api, db)
}
