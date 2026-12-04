package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/assets/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// VehicleUsageRoute ...
func VehicleUsageRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.VehicleUsageController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/vehicle-usage")

	route.GET("", token.ValidateAll(), ctrl.GetAll)
	route.GET("/availability", token.ValidateAll(), ctrl.Availability)
	route.GET("/driver", token.ValidateAll(), ctrl.Driver)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.POST("", token.ValidateAll(), ctrl.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), ctrl.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), ctrl.Delete)
}
