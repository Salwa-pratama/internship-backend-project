package role

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type RoleController struct {
	service RoleService
}

func NewRoleController(service RoleService) *RoleController {
	return &RoleController{service: service}
}

func (c *RoleController) GetRoles(ctx *fiber.Ctx) error {
	search := ctx.Query("search")

	page, err := strconv.Atoi(ctx.Query("page", "1"))
	if err != nil {
		page = 1
	}

	limit, err := strconv.Atoi(ctx.Query("limit", "10"))
	if err != nil {
		limit = 10
	}

	result, err := c.service.GetRoles(search, page, limit)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to fetch roles",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(result)
}
