package packages
import "github.com/gofiber/fiber/v2"
type Controller struct {
	service Service
}
func NewPackagesController(service Service) *Controller{
	return &Controller{service: service}
}

// GET  /api/billings/packages
func (c *Controller) GetPackages(ctx *fiber.Ctx) error {
	data, err := c.service.GetAll()
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"data": data})
}
