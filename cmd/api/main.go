package main

import (
	"be-wahcah-cbt/config"
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/edit_packages"
	"be-wahcah-cbt/internal/router"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Konek DB
	db := config.NewDatabase()

	// 2. Auto Migrate (Hanya di dev environment)
	db.AutoMigrate(
		&edit_packages.Package{},
		&login.Role{},
		&login.Permission{},
		&login.User{},
		&login.Institution{},
		&login.Participant{},
	)

	// Seeder
	if err := config.SeedRoles(db); err != nil {
		panic(err)
	}

	// 3. Init App
	app := fiber.New()

	// 4. Setup Routes
	router.SetupRoutes(app, db)

	// 5. Start (Port 8080 sesuai expose dockerfile)
	app.Listen(":8080")
}
