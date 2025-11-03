package main

import (
	"fmt"
	"os"
	"rakamin_evermos/config"
	"rakamin_evermos/models"
	"rakamin_evermos/routes"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {

	// Inisialisasi database
	config.InitDB()
	// Migrasi skema database
	config.SeedData()
	// AutoMigrate models
	config.DB.AutoMigrate(
		&models.User{},
		&models.Toko{},
		&models.Alamat{},
		&models.Kategori{},
		&models.Produk{},
		&models.LogProduk{},
		&models.Transaksi{},
		&models.DetailTransaksi{},
	)

	// Inisialisasi Fiber app
	app := fiber.New()
	// Serve static files dari folder "uploads"
	app.Static("/uploads", "./uploads")

	// Middleware CORS
	// Mengizinkan semua origin dan header tertentu untuk akses API
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",                                           // Mengizinkan semua origin
		AllowHeaders: "Origin, Content-Type, Accept, Authorization", // Header yang diizinkan
	}))

	app.Use(limiter.New(limiter.Config{
		Max:        60,              // Maksimum 60 permintaan
		Expiration: 1 * time.Minute, // Periode 1 menit
	}))

	// Middleware logger untuk mencatat setiap permintaan
	app.Use(logger.New())
	// Mengatur semua rute
	routes.SetupRoutes(app)
	// Menjalankan server pada port yang ditentukan di file .env atau default 8080
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = ":8080"
	}

	// Menampilkan pesan bahwa server berjalan
	fmt.Println("Server running on http://localhost" + port)
	app.Listen(port)
}
