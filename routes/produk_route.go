package routes

import (
	"rakamin_evermos/controllers"
	"rakamin_evermos/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupProductRoutes mengatur rute untuk operasi produk
func SetupProductRoutes(app *fiber.App) {
	// Rute publik
	app.Get("/product", controllers.GetAllProduct)
	app.Get("/product/:id", controllers.GetProductByID)

	// Rute yang dilindungi oleh JWT
	product := app.Group("/product", middleware.JWTProtected)
	product.Post("/", controllers.CreateProduct)
	product.Put("/:id", controllers.UpdateProduct)
	product.Delete("/:id", controllers.DeleteProduct)
}
