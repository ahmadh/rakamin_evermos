package routes

import (
	"rakamin_evermos/controllers"
	"rakamin_evermos/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupTrxRoutes mengatur rute untuk operasi transaksi
func SetupTrxRoutes(app *fiber.App) {
	trx := app.Group("/trx", middleware.JWTProtected)

	trx.Get("/", controllers.GetAllTrx)
	trx.Get("/:id", controllers.GetTrxByID)
	trx.Post("/", controllers.CreateTrx)
	trx.Put("/:id/status", controllers.UpdateStatusTrx)
}
