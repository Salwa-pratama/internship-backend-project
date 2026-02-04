package main

import (
	"be-wahcah-cbt/config"
	"be-wahcah-cbt/internal/modules/auth/login"
	"be-wahcah-cbt/internal/modules/billing/list_packages"
	"be-wahcah-cbt/internal/router"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: No .env file found, relying on system env vars")
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	log.Printf("Starting App in [%s] mode...", appEnv)

	db := config.NewDatabase()

	log.Println("Running AutoMigrate...")
	err := db.AutoMigrate(
		&login.Role{},
		&login.Permission{},
		&login.User{},
		&login.Institution{},
		&login.Participant{},
		&list_packages.Package{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	if appEnv == "development" {
		log.Println("Running Seeder (Development Mode)...")
		if err := config.SeedAll(db); err != nil {
			log.Printf("Warning: Seeding error: %v", err)
		}
	} else {
		log.Println("Skipping Seeder (Production Mode)")
	}

	fiberConfig := fiber.Config{
		AppName: "Wahcah CBT API",
	}

	if appEnv == "production" {
		fiberConfig.EnablePrintRoutes = false
		fiberConfig.Prefork = true
	}

	app := fiber.New(fiberConfig)

	var allowOrigins string

	if appEnv == "development" {
		allowOrigins = "*"
		log.Println("CORS Policy: Allow ALL (*)")
	} else {
		allowOrigins = os.Getenv("ALLOWED_ORIGINS")
		if allowOrigins == "" {
			log.Println("WARNING: ALLOWED_ORIGINS is empty in production! defaulting to same-origin.")
		} else {
			log.Printf("CORS Policy: Allow specific origins (%s)", allowOrigins)
		}
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins: allowOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, HEAD, PUT, DELETE, PATCH",
	}))

	router.SetupRoutes(app, db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	app.Listen(":" + port)
}
