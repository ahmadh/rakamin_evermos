package routes

import (
	"rakamin_evermos/controllers"
	"rakamin_evermos/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupKategoriRoutes mengatur rute untuk operasi kategori
func SetupKategoriRoutes(app *fiber.App) {
	// Rute publik
	app.Get("/category", controllers.GetAllKategori)
	app.Get("/category/:id", controllers.GetKategoriByID)

	// Rute yang dilindungi oleh JWT dan hanya dapat diakses oleh admin
	kategori := app.Group("/category", middleware.JWTProtected, middleware.AdminOnly)
	kategori.Post("/", controllers.CreateKategori)
	kategori.Put("/:id", controllers.UpdateKategori)
	kategori.Delete("/:id", controllers.DeleteKategori)
}
