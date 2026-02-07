package institutions

import (
	"be-wahcah-cbt/internal/util"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateInstitutionRequest

	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	
	errors := util.ValidateStruct(req)
	if len(errors) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(errors)
	}

	
	userID := uint(1)

	
	dto := CreateInstitutionDTO{
		Name:     req.Name,
		Category: req.Category,
		Alamat:   req.Alamat,
		NoWA:     req.NoWA,
	}

	
	if err := h.service.CreateInstitution(dto, userID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "institution created successfully",
	})
}
