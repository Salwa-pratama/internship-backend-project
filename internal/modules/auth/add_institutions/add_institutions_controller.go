package add_institutions

import (
	"be-wahcah-cbt/internal/util"
	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

func NewInstitutionController(service Service) *Controller {
	return &Controller{service}
}

func (c *Controller) Create(ctx *fiber.Ctx) error {
	var req CreateInstitutionRequest
	
	// 1. Parsing Body
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	// 2. Validasi Input
	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(400).JSON(fiber.Map{"validation": errs})
	}

	// 3. Ambil User ID dari Locals
	// Di main, biasanya userID disimpan di Locals oleh Middleware JWT.
	// Kita gunakan type assertion .(uint) agar sesuai dengan parameter Service.
	userID := ctx.Locals("user_id").(uint)

	// 4. Mapping ke DTO
	dto := CreateInstitutionDTO{
		Name:     req.Name,
		Category: req.Category,
		Alamat:   req.Alamat,
		NoWA:     req.NoWA,
	}

	// 5. Panggil Service
	if err := c.service.CreateInstitution(dto, userID); err != nil {
		// Menggunakan 401 atau 400 sesuai dengan logika kegagalan di login
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// 6. Response Sukses
	// Catatan: Di main, login mengembalikan ctx.JSON(res). 
	// Karena CreateInstitution tidak mengembalikan data (hanya error), 
	// maka menggunakan fiber.Map untuk pesan sukses sudah benar.
	return ctx.JSON(fiber.Map{"message": "institution created successfully"})
}