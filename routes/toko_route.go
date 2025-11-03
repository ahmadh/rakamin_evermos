package routes

import (
	"rakamin_evermos/controllers"
	"rakamin_evermos/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupTokoRoutes mengatur rute untuk operasi toko
func SetupTokoRoutes(app *fiber.App) {
	toko := app.Group("/toko", middleware.JWTProtected)

	toko.Get("/", controllers.GetAllToko)
	toko.Get("/my", controllers.GetMyToko)
	toko.Get("/:id_toko", controllers.GetTokoByID)
	toko.Put("/:id_toko", controllers.UpdateToko)
}
