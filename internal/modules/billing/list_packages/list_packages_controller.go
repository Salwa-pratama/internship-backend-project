package list_packages

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Controller interface {
	GetList(c *fiber.Ctx) error
}

type controller struct {
	svc Service
}

func ListPackagesController(svc Service) Controller {
	return &controller{svc: svc}
}

func (h *controller) GetList(c *fiber.Ctx) error {
	// Query params sesuai docs:
	// /billing/packages?nama_paket=...&status=...&page=...&limit=...
	namaPaket := c.Query("nama_paket", "")
	status := c.Query("status", "")

	// default pagination
	page := parseIntDefault(c.Query("page", ""), 1)
	limit := parseIntDefault(c.Query("limit", ""), 10)

	// sanitasi minimal
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	req := ListPackagesRequest{
		NamaPaket: namaPaket,
		Status:    status,
		Page:      page,
		Limit:     limit,
	}

	resp, err := h.svc.GetList(req)
	if err != nil {
		// format error sederhana
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status": "error",
			"error":  err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
