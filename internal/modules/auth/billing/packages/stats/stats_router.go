package stats

import "github.com/gofiber/fiber/v2"

func RegisterStatsRoutes(
    router fiber.Router,
    controller *StatsController,
) {
    stats := router.Group("/packages/stats")
    stats.Get("/", controller.GetStats)
}