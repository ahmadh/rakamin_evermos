package controllers

import (
	"rakamin_evermos/config"
	"rakamin_evermos/models"

	"github.com/gofiber/fiber/v2"
)

// GET /kategori untuk mendapatkan semua kategori dengan pagination dan pencarian
func GetAllKategori(c *fiber.Ctx) error {
	var kategori []models.Kategori
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)
	search := c.Query("search", "")

	offset := (page - 1) * limit
	query := config.DB.Model(&models.Kategori{})

	if search != "" {
		query = query.Where("nama_category LIKE ?", "%"+search+"%")
	}

	var total int64
	query.Count(&total)
	query.Offset(offset).Limit(limit).Find(&kategori)

	return c.JSON(fiber.Map{
		"status": true,
		"data":   kategori,
		"meta": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GET /kategori/:id untuk mendapatkan kategori berdasarkan ID
func GetKategoriByID(c *fiber.Ctx) error {
	id := c.Params("id")

	var kategori models.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": false, "message": "Kategori tidak ditemukan"})
	}

	return c.JSON(fiber.Map{"status": true, "data": kategori})
}

// POST /kategori untuk menambahkan kategori baru (hanya admin)
func CreateKategori(c *fiber.Ctx) error {
	role := c.Locals("role")
	if role != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"status":  false,
			"message": "Hanya admin yang dapat menambah kategori",
		})
	}

	var input struct {
		NamaKategori string `json:"nama_category"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Input tidak valid"})
	}

	if input.NamaKategori == "" {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Nama kategori wajib diisi"})
	}

	kategori := models.Kategori{NamaKategori: input.NamaKategori}
	config.DB.Create(&kategori)

	return c.JSON(fiber.Map{"status": true, "message": "Kategori berhasil ditambahkan", "data": kategori})
}

// PUT /kategori/:id untuk memperbarui kategori (hanya admin)
func UpdateKategori(c *fiber.Ctx) error {
	role := c.Locals("role")
	if role != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"status":  false,
			"message": "Hanya admin yang dapat mengubah kategori",
		})
	}

	id := c.Params("id")

	var kategori models.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": false, "message": "Kategori tidak ditemukan"})
	}

	var input struct {
		NamaKategori string `json:"nama_category"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Input tidak valid"})
	}

	if input.NamaKategori == "" {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Nama kategori wajib diisi"})
	}

	kategori.NamaKategori = input.NamaKategori
	config.DB.Save(&kategori)

	return c.JSON(fiber.Map{"status": true, "message": "Kategori berhasil diperbarui", "data": kategori})
}

// DELETE /kategori/:id untuk menghapus kategori (hanya admin)
func DeleteKategori(c *fiber.Ctx) error {
	role := c.Locals("role")
	if role != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"status":  false,
			"message": "Hanya admin yang dapat menghapus kategori",
		})
	}

	id := c.Params("id")

	var kategori models.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"status": false, "message": "Kategori tidak ditemukan"})
	}

	config.DB.Delete(&kategori)
	return c.JSON(fiber.Map{"status": true, "message": "Kategori berhasil dihapus"})
}
