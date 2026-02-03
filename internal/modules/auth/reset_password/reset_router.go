package reset_password

import (
	"be-wahcah-cbt/internal/modules/auth/login"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	loginRepo := login.NewLoginRepository(db)
	resetService := NewResetService(loginRepo)
	resetController := NewResetController(resetService)

	auth := router.Group("/auth")
	auth.Post("/reset-password", resetController.ResetPassword)
}