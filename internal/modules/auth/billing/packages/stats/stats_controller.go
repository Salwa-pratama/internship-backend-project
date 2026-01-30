package stats

import "github.com/gofiber/fiber/v2"

type StatsController struct {
    Service *StatsService
}

func (c *StatsController) GetStats(ctx *fiber.Ctx) error {
    data, err := c.Service.GetPackageStats()
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{
            "message": "failed to get package stats",
        })
    }

    return ctx.JSON(data)
}