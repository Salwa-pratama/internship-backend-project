package permissions

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

func NewPermissionController(service Service) *Controller {
	return &Controller{service}
}

/* ===== GET ===== */
func (c *Controller) GetPermissions(ctx *fiber.Ctx) error {
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	search := ctx.Query("search", "")

	res, err := c.service.GetPermissions(limit, search)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"data": res,
	})
}

/* ===== POST ===== */
func (c *Controller) CreatePermission(ctx *fiber.Ctx) error {
	var req CreatePermissionRequest

	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "invalid request body",
		})
	}

	res, err := c.service.CreatePermission(req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(201).JSON(res)
}
