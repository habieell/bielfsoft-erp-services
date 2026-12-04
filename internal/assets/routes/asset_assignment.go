package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/assets/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AssetAssignmentRoute ...
func AssetAssignmentRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AssetAssignmentController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/asset-assignment")

	route.GET("", token.ValidateAll(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.POST("", token.ValidateAdminOrHR(), ctrl.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), ctrl.Update)
	route.POST("/:id/return", token.ValidateAdminOrHR(), ctrl.Return)
	route.DELETE("/:id", token.ValidateAdminOrHR(), ctrl.Delete)
}
