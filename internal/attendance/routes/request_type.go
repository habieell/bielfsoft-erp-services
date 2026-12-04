package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// RequestTypeRoute ...
func RequestTypeRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.RequestTypeController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/request-type")

	// routes
	route.GET("", token.ValidateAll(), controllers.GetAll)
	route.GET("/:id", token.ValidateAll(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
