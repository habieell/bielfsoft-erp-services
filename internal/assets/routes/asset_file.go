package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/assets/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AssetFileRoute ...
func AssetFileRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AssetFileController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/asset-file")

	route.GET("", token.ValidateAll(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.POST("", token.ValidateAdminOrHR(), ctrl.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), ctrl.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), ctrl.Delete)
}
