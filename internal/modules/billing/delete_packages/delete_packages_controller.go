package delete_packages
import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DeletePackagesController struct {
	service DeletePackagesService
}
func NewDeletePackagesController(service DeletePackagesService) *DeletePackagesController{
	return &DeletePackagesController{
		service: service,
	}
}
func (c *DeletePackagesController) Delete(ctx *fiber.Ctx) error {
	KodeSku := strings.TrimSpace(ctx.Params("kode_sku"))
	if KodeSku == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status": "error",
			"massage": "kode_sku is required",
		})
	}
	err := c.service.DeleteByKodeSKU(KodeSku)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status": "error",
				"massage": "package not found",
			})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status": "error",
			"massage": "failed to delete package",
		})
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"massage": "package deleted successfully",
	})
}
