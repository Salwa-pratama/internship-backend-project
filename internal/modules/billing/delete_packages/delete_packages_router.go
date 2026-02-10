package delete_packages

import "github.com/gofiber/fiber/v2"

func InitRoutes(r fiber.Router, controller *DeletePackagesController) {
	r.Delete("/:kode_sku", controller.Delete)
}
