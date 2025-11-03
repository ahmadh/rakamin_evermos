package routes

import (
	"rakamin_evermos/controllers"

	"github.com/gofiber/fiber/v2"
)

// SetupProvCityRoutes mengatur rute untuk operasi provinsi dan kota
func SetupProvCityRoutes(app *fiber.App) {
	app.Get("/provcity/listprovincies", controllers.GetListProvincies)
	app.Get("/provcity/listcities/:prov_id", controllers.GetListCities)
	app.Get("/provcity/detailprovince/:prov_id", controllers.GetDetailProvince)
	app.Get("/provcity/detailcity/:city_id", controllers.GetDetailCity)
}
