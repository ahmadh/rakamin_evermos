package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// Base URL untuk API wilayah Indonesia dari emsifa.com
const baseURL = "https://www.emsifa.com/api-wilayah-indonesia/api"

// GET /provincies untuk mendapatkan semua provinsi
func GetListProvincies(c *fiber.Ctx) error {
	resp, err := http.Get(fmt.Sprintf("%s/provinces.json", baseURL))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Gagal mengambil data provinsi"})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data interface{}
	json.Unmarshal(body, &data)

	return c.JSON(fiber.Map{"status": true, "data": data})
}

// GET /cities/:prov_id untuk mendapatkan semua kota dalam provinsi tertentu
func GetListCities(c *fiber.Ctx) error {
	provID := c.Params("prov_id")
	resp, err := http.Get(fmt.Sprintf("%s/regencies/%s.json", baseURL, provID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Gagal mengambil data kota"})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data interface{}
	json.Unmarshal(body, &data)

	return c.JSON(fiber.Map{"status": true, "data": data})
}

// GET /districts/:city_id untuk mendapatkan semua kecamatan dalam kota tertentu
func GetDetailProvince(c *fiber.Ctx) error {
	provID := c.Params("prov_id")
	resp, err := http.Get(fmt.Sprintf("%s/province/%s.json", baseURL, provID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Gagal mengambil detail provinsi"})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data interface{}
	json.Unmarshal(body, &data)

	return c.JSON(fiber.Map{"status": true, "data": data})
}

// GET /city/:city_id untuk mendapatkan detail kota tertentu
func GetDetailCity(c *fiber.Ctx) error {
	cityID := c.Params("city_id")
	resp, err := http.Get(fmt.Sprintf("%s/regency/%s.json", baseURL, cityID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Gagal mengambil detail kota"})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var data interface{}
	json.Unmarshal(body, &data)

	return c.JSON(fiber.Map{"status": true, "data": data})
}
