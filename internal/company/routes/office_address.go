package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/company/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// OfficeAddressRoute ...
func OfficeAddressRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.OfficeAddressController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/office-address")

	// routes
	route.GET("", token.ValidateAdminOrHR(), controllers.GetAll)
	route.GET("/:id", token.ValidateAdminOrHR(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
