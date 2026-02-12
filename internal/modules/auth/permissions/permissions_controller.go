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
