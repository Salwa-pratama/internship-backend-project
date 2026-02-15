package add_packages

import (
	"be-wahcah-cbt/internal/util"

	"github.com/gofiber/fiber/v2"
)

// type Service interface {
// 	AddPackage(req AddPackageRequest) (AddPackageResponse, error)
// }

type Controller struct {
	service Service
}

func NewAddPackagesController(service Service) *Controller {
	return &Controller{service: service}
}

// POST /billing/add_package
func (c *Controller) AddPackages(ctx *fiber.Ctx) error {
	var req AddPackagesRequest

	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON body",
		})
	}

	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"validation": errs,
		})
	}

	res, err := c.service.AddPackage(req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(res)
}
