package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// BusinessTripFinanceRoute ...
func BusinessTripFinanceRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.BusinessTripFinanceController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/business-trip/finance")

	// list
	route.GET("", token.ValidateAdminOrFinance(), ctrl.List)

	// detail
	route.GET("/:id", token.ValidateAdminOrFinance(), ctrl.GetOne)

	// advance
	route.POST("/advance/:advance_id/approve", token.ValidateAdminOrFinance(), ctrl.Approve)
	route.POST("/advance/:advance_id/pay", token.ValidateAdminOrFinance(), ctrl.PayAdvance)
	route.POST("/advance/:advance_id/realization", token.ValidateAdminOrFinance(), ctrl.Realization)

	// pay realization
	route.POST("/advance/:advance_id/realization/pay", token.ValidateAdminOrFinance(), ctrl.PayRealization)

	route.POST("/:id/reimbursement/approve", token.ValidateAdminOrFinance(), ctrl.ApproveReimbursement)

	route.POST("/:id/payment", token.ValidateAdminOrFinance(), ctrl.Payment)
}
