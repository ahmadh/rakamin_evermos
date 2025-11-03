package utils

import (
	"rakamin_evermos/config"
	"rakamin_evermos/models"
)

// CreateLogProduk membuat log perubahan untuk produk tertentu
func CreateLogProduk(produk models.Produk) {
	log := models.LogProduk{
		ProdukID:      produk.ID,
		NamaProduk:    produk.NamaProduk,
		Slug:          produk.Slug,
		HargaReseller: produk.HargaReseller,
		HargaKonsumen: produk.HargaKonsumen,
		Deskripsi:     produk.Deskripsi,
		TokoID:        produk.TokoID,
		CategoryID:    produk.CategoryID,
	}

	config.DB.Create(&log)
}
