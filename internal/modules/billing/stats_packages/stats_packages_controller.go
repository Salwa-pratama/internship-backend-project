package stats_packages

import "github.com/gofiber/fiber/v2"

type Controller struct {
	service Service
}

func NewStatsPackagesController(service Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) GetStats(ctx *fiber.Ctx) error {
	result, err := c.service.GetPackageStats()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "failed to get package statistics",
		})
	}

	return ctx.JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}
