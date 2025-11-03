package routes

import (
	"rakamin_evermos/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupAuthRoutes mengatur rute untuk autentikasi pengguna
func SetupAuthRoutes(app *fiber.App) {
	app.Post("/auth/login", controllers.Login)
	app.Post("/auth/register", controllers.Register)
}
