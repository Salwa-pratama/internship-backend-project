<<<<<<< HEAD
package main

import (
	"be-wahcah-cbt/config"
	"be-wahcah-cbt/internal/database/migrations"
	"be-wahcah-cbt/internal/database/seeding"

	"be-wahcah-cbt/internal/router"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// 1. Konek DB
	db := config.NewDatabase()

	// 2. Auto Migrate (Hanya di dev environment)
	migrations.Migration001(db)

	// Seeder roles, note : Hanya di dev environment
	if err := seeding.SeedRoles(db); err != nil {
		panic(err)
	}
	// Seeder , note : Hanya di dev environment
	if err := seeding.SeedUsers(db); err != nil {
		panic(err)
	}
	// 3. Init App
	app := fiber.New()

	// Method allowrd
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// 4. Setup Routes
	router.SetupRoutes(app, db)

	// 5. Start (Port 8080 sesuai expose dockerfile)
	app.Listen(":8080")
}
=======
package main

import (
	"be-wahcah-cbt/config"
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
	"be-wahcah-cbt/internal/router"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Konek DB
	db := config.NewDatabase()

	// 2. Auto Migrate (Hanya di dev environment)
	db.AutoMigrate(
		&login.Role{},
		&login.Permission{},
		&login.User{},
		&login.Institution{},
		&login.Participant{},
		&list_packages.Package{},
	)

	// Seeder
	if err := config.SeedAll(db); err != nil {
		panic(err)
	}

	// 3. Init App
	app := fiber.New()

	// 4. Setup Routes
	router.SetupRoutes(app, db)

	// 5. Start (Port 8080 sesuai expose dockerfile)
	app.Listen(":8080")
}
>>>>>>> origin/main
