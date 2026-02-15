package add_institutions 

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InitRoutes(router fiber.Router, db *gorm.DB) {
	// 1. Inisialisasi semua Repository yang dibutuhkan service
	repo := NewRepository(db)
	participantRepo := NewParticipantRepository(db) 
	roleRepo := NewRoleRepository(db)               

	// 2. Inisialisasi Service dengan semua repo tadi
	service := NewService(db, repo, participantRepo, roleRepo)

	// 3. Inisialisasi Controller
	controller := NewInstitutionController(service)

	// 4. Daftarkan Route
	router.Post("/add-institutions", controller.Create)
}