package reset_password

import (
	"be-wahcah-cbt/internal/util"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

func NewResetController(service Service) *Controller {
	return &Controller{service}
}

func (c *Controller) ResetPassword(ctx *fiber.Ctx) error {
	var req ResetPasswordRequest

	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"error": "Invalid JSON",
		})
	}

	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"validation": errs,
		})
	}

	if err := c.service.ResetPassword(req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "Password berhasil diperbarui",
		"status" : "success",
	})
}
