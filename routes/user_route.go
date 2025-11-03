package routes

import (
	"rakamin_evermos/controllers"
	"rakamin_evermos/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupUserRoutes mengatur rute untuk operasi pengguna
func SetupUserRoutes(app *fiber.App) {
	user := app.Group("/user", middleware.JWTProtected)

	// Rute profil pengguna
	user.Get("/", controllers.GetMyProfile)
	user.Put("/", controllers.UpdateMyProfile)

	// Rute alamat pengguna
	user.Get("/alamat", controllers.GetAllAlamat)
	user.Get("/alamat/:id", controllers.GetAlamatByID)
	user.Post("/alamat", controllers.CreateAlamat)
	user.Put("/alamat/:id", controllers.UpdateAlamat)
	user.Delete("/alamat/:id", controllers.DeleteAlamat)
}
