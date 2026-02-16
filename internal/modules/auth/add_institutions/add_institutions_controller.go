package add_institutions

import (
	"be-wahcah-cbt/internal/util"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service Service
}

func NewInstitutionController(service Service) *Controller {
	return &Controller{service}
}

func (c *Controller) Create(ctx *fiber.Ctx) error {
	var req CreateInstitutionRequest

	// 1. Parsing Form Data (Text Fields)
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "fail",
			"message": "Invalid form data",
		})
	}

	// 2. Validasi Input Text
	if errs := util.ValidateStruct(req); errs != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "fail",
			"message": "Validation failed",
			"errors":  errs,
		})
	}

	// 3. Handle File Upload (Logo)
	logoFilename := "default.png" // Nilai default jika tidak ada upload

	// Ambil file dari key "logo"
	file, errFile := ctx.FormFile("logo")

	// Jika ada file yang diupload (tidak error)
	if errFile == nil {
		// A. Validasi Ukuran (Max 2MB)
		if file.Size > 2*1024*1024 {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "fail",
				"message": "Image size too large (max 2MB)",
			})
		}

		// B. Validasi Ekstensi
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "fail",
				"message": "Invalid image format. Allowed: jpg, jpeg, png",
			})
		}

		// C. Generate Nama File Unik (Timestamp + Random/UserID)
		// Format: logo-{timestamp}.png
		logoFilename = fmt.Sprintf("logo-%d%s", time.Now().UnixNano(), ext)

		// D. Simpan File ke Folder Server
		// Pastikan folder "./uploads/logos" sudah dibuat sebelumnya!
		savePath := fmt.Sprintf("./uploads/logos/%s", logoFilename)

		if err := ctx.SaveFile(file, savePath); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "fail",
				"message": "Failed to save logo image",
			})
		}
	}

	// 4. Ambil User ID (Logic Auth sebelumnya)
	userVal := ctx.Locals("user_id")
	var userID uint
	if userVal != nil {
		if v, ok := userVal.(uint); ok {
			userID = v
		} else if v, ok := userVal.(float64); ok {
			userID = uint(v)
		}
	} else {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "Unauthorized"})
	}

	// 5. Mapping ke DTO
	dto := CreateInstitutionDTO{
		Name:     req.Name,
		Category: req.Category,
		Alamat:   req.Alamat,
		NoWA:     req.NoWA,
		Status:   req.Status,
		Logo:     logoFilename, // Masukkan nama file yang baru dibuat
	}

	// 6. Panggil Service
	if err := c.service.CreateInstitution(dto, userID); err != nil {
		// Jika gagal simpan DB, idealnya hapus file yang sudah terupload (opsional)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	// 7. Response
	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Institution created successfully",
		"data": fiber.Map{
			"logo_url": logoFilename, // Client nanti akses via static path
		},
	})
}
