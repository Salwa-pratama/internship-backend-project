package forgotpassword

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(api fiber.Router, db *gorm.DB) {
	repo := login.NewLoginRepository(db)
	service := NewForgotService(repo)
	controller := NewForgotController(service)

	auth := api.Group("/auth")
	auth.Post("/forgot-password", controller.ForgotPassword)
}
