package institutions

import (
	"be-wahcah-cbt/internal/util"
	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

// Menyesuaikan nama konstruktor agar seragam dengan login_controller
func NewInstitutionController(service Service) *Controller {
	return &Controller{service}
}

// Menggunakan 'ctx' dan '400' langsung agar identik dengan fitur login
func (c *Controller) Create(ctx *fiber.Ctx) error {
	var req CreateInstitutionRequest
	
	// 1. Parsing Body
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	// 2. Validasi Input - Menggunakan key "validation" agar seragam
	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(400).JSON(fiber.Map{"validation": errs})
	}

	// 3. Ambil User ID (Placeholder)
	userID := uint(1)

	// 4. Mapping ke DTO
	dto := CreateInstitutionDTO{
		Name:     req.Name,
		Category: req.Category,
		Alamat:   req.Alamat,
		NoWA:     req.NoWA,
	}

	// 5. Panggil Service
	if err := c.service.CreateInstitution(dto, userID); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// 6. Response Sukses
	return ctx.JSON(fiber.Map{"message": "institution created successfully"})
}