package router

import (
	"be-wahcah-cbt/internal/modules/auth/login"
<<<<<<< HEAD
	"be-wahcah-cbt/internal/modules/auth/billing/packages/stats"
=======
	"be-wahcah-cbt/internal/modules/auth/reset_password"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
>>>>>>> origin/main

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	app.Use(logger.New())

	api := app.Group("/api")

	// Panggil Resepsionis Login
	login.InitRoutes(api, db)
<<<<<<< HEAD

	statsRepo := &stats.StatsRepository{
		DB: db,
	}

	statsService := &stats.StatsService{
		Repo: statsRepo,
	}

	statsController := &stats.StatsController{
		Service: statsService,
	}

	stats.RegisterStatsRoutes(api, statsController)
=======
	// Reset Password
	reset_password.InitRoutes(api, db)
	list_packages.InitRoutes(api, db)
>>>>>>> origin/main
}
