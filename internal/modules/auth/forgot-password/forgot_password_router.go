package forgotpassword

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(api fiber.Router, db *gorm.DB) {
	service := NewForgotService(db)
	controller := NewForgotController(service)

	auth := api.Group("/auth")
	auth.Post("/forgot-password", controller.ForgotPassword)
}
