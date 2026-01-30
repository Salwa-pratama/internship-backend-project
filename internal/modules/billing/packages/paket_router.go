package packages

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	//"be-wahcah-cbt/internal/modules/billing/packages"
)


func InitPaketRoutes(router fiber.Router, db *gorm.DB) {
	repo := NewPaketRepository(db)
	svc := NewPaketService(repo)
	ctrl := NewPaketHandler(svc)


	billing := router.Group("/billing")
	billing.Post("/packages", ctrl.Create)
}
// func InitRoutes(router fiber.Router, db *gorm.DB) {
// 	repo := NewPaketRepository(db)
// 	svc := NewPaketService(repo)
// 	ctrl := NewPaketHandler(svc)

// 	auth := router.Group("/auth")
// 	auth.Post("/login", ctrl.Login)
// 	auth.Post("/register-test", ctrl.RegisterTest) // Endpoint sementara
// }
