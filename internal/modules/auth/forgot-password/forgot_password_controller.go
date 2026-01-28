package forgotpassword

import (
	"be-wahcah-cbt/internal/util"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

func NewController(service Service) *Controller {
	return &Controller{service}
}

func (c *Controller) ForgotPassword(ctx *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request",
			"status":  "error",
		})
	}

	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"validation": errs,
		})
	}

	c.service.ForgotPassword(req.Email)

	return ctx.JSON(fiber.Map{
		"message": "Jika email terdaftar, link reset password telah dikirim",
		"status":  "OK",
	})
}
