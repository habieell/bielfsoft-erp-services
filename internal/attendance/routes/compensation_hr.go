package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

func CompensationHRRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.CompensationHRController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/compensation-hr")
	route.GET("", token.ValidateAdminOrHR(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAdminOrHR(), ctrl.GetOne)
	route.PATCH("/:id/decision", token.ValidateAdminOrHR(), ctrl.Decision)
}
