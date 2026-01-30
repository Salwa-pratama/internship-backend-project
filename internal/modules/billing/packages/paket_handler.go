package packages


import (
"github.com/gofiber/fiber/v2"
"github.com/go-playground/validator/v10"
)


var validate = validator.New()


type Handler struct {
	service Service
}


func NewPaketHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreatePackageRequest


	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"message": "invalid request body",
		})
	}


	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": "error",
			"message": err.Error(),
		})
	}


	pkg, err := h.service.Create(req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "error",
			"message": err.Error(),
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"status": "success",
		"message": "Paket berhasil ditambahkan",
		"data": pkg,
	})
}