package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
)

// PublicRoute ...
func PublicRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.PublicController)

	route := rg.Group("/attendance/public")

	route.GET("/approval/:id", ctrl.GetApproval)
}
