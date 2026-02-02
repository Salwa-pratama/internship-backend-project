package router

import (
	"be-wahcah-cbt/internal/modules/auth/login"
//<<<<<<< HEAD
	"be-wahcah-cbt/internal/modules/billing/add_packages"
//=======
	"be-wahcah-cbt/internal/modules/auth/reset_password"
//>>>>>>> main

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	app.Use(logger.New())

	api := app.Group("/api")

	// Panggil Resepsionis Login
	login.InitRoutes(api, db)
//<<<<<<< HEAD
	// packages.InitPaketRoutes(api, db)
//=======
	// Reset Password
	reset_password.InitRoutes(api, db)
//>>>>>>> main

	add_packages.InitPaketRoutes(api, db)
}
