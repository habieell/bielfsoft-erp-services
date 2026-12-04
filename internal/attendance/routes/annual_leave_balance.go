package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AnnualLeaveBalanceRoute ...
func AnnualLeaveBalanceRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AnnualLeaveBalanceController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/annual-leave-balance")

	route.GET("", token.ValidateAdminOrHR(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAdminOrHR(), ctrl.GetOne)
	route.POST("", token.ValidateAdminOrHR(), ctrl.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), ctrl.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), ctrl.Delete)
}
