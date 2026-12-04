package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/contract/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// ComponentTypeRoute ...
func ComponentTypeRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.ComponentTypeController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/component-type")

	route.GET("", token.ValidateAll(), controllers.GetAll)
	route.GET("/:id", token.ValidateAll(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
