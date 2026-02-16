package router

import (
	"be-wahcah-cbt/internal/modules/auth/add_institutions"
	"be-wahcah-cbt/internal/modules/auth/add_permissions"
	forgotpassword "be-wahcah-cbt/internal/modules/auth/forgot-password"
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/auth/reset_password"
	"be-wahcah-cbt/internal/modules/auth/role"
	"be-wahcah-cbt/internal/modules/billing/add_packages"
	"be-wahcah-cbt/internal/modules/billing/delete_packages"
	"be-wahcah-cbt/internal/modules/billing/edit_packages"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
	stats_packages "be-wahcah-cbt/internal/modules/billing/stats_packages"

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
	forgotpassword.InitRoutes(api, db)
	// Reset Password
	reset_password.InitRoutes(api, db)
	// list Packages
	list_packages.InitRoutes(api, db)

	// Permissions
	add_permissions.InitRoutes(api, db)
	// Get Roles
	role.RoleRouter(api, db)
	add_packages.InitPaketRoutes(api, db)

	stats_packages.InitStatsRoutes(api, db)
	delete_packages.InitRoutes(api, db)
	add_institutions.InitRoutes(api, db)

}
