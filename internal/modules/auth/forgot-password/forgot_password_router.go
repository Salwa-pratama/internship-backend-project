package forgotpassword

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(api fiber.Router, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo, os.Getenv("FRONTEND_URL"))
	controller := NewController(service)

	auth := api.Group("/auth")
	auth.Post("/forgot-password", controller.ForgotPassword)
}
