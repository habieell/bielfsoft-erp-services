package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// BusinessTripAdminRoute ...
func BusinessTripAdminRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.BusinessTripAdminController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/business-trip/admin")

	route.GET("", token.ValidateAdmin(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAdmin(), ctrl.GetOne)
}
