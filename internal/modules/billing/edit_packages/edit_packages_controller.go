package edit_packages

import (
	"be-wahcah-cbt/internal/util"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Controller handles HTTP requests for package operations
type Controller struct {
	service Service
}

// NewPackageController creates a new package controller instance
func NewEditPackagesController(service Service) *Controller {
	return &Controller{service: service}
}

// UpdatePackage handles PUT /billing/packages/:id
func (c *Controller) UpdatePackage(ctx *fiber.Ctx) error {
	kodeSKU := ctx.Params("kode_sku")

	var req UpdatePackageRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(400).JSON(fiber.Map{"validation": errs})
	}

	if err := c.service.UpdatePackage(kodeSKU, req); err != nil {
		if err == gorm.ErrRecordNotFound {
			return ctx.Status(404).JSON(fiber.Map{"error": "Package not found"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(UpdatePackageResponse{
		Status:  "success",
		Message: "Paket berhasil diperbarui",
	})
}
