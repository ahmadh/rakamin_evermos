package config

import (
	"fmt"
	"rakamin_evermos/models"
)

func SeedData() {
	var count int64
	// Cek apakah sudah ada data kategori
	DB.Model(&models.Kategori{}).Count(&count)
	if count == 0 {
		listKategori := []models.Kategori{
			{NamaKategori: "Fashion Wanita"},
			{NamaKategori: "Fashion Pria"},
			{NamaKategori: "Fashion Anak"},
		}
		if err := DB.Create(&listKategori).Error; err != nil {
			fmt.Println("Gagal membuat kategori default:", err)
		} else {
			fmt.Println("Kategori default berhasil dibuat")
		}
	}
}
