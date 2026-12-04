package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// BusinessTripEmployeeRoute ...
func BusinessTripEmployeeRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.BusinessTripEmployeeController)

	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/business-trip/employee")

	// information
	route.GET("/me", token.ValidateAdminOrEmployee(), ctrl.Me)
	route.GET("/request-me", token.ValidateAdminOrEmployee(), ctrl.RequestMe)
	route.GET("/history", token.ValidateAdminOrEmployee(), ctrl.History)

	// reimbursement information (karyawan)
	route.GET("/reimbursements/me", token.ValidateAdminOrEmployee(), ctrl.MyReimbursements)
	route.GET("/reimbursements/:reimbursement_id", token.ValidateAdminOrEmployee(), ctrl.GetReimbursement)
	route.GET("/:id/reimbursements", token.ValidateAdminOrEmployee(), ctrl.ReimbursementsByRequest)

	// detail dinas
	route.GET("/:id", token.ValidateAdminOrEmployee(), ctrl.GetOne)

	// submission dinas
	route.POST("", token.ValidateAdminOrEmployee(), ctrl.Create)
	route.POST("/:id/cancel", token.ValidateAdminOrEmployee(), ctrl.Cancel)
	route.POST("/:id/approve", token.ValidateAdminOrEmployee(), ctrl.Approve)
	route.POST("/:id/reject", token.ValidateAdminOrEmployee(), ctrl.Reject)

	// reimbursement & realization
	route.POST("/:id/reimbursements", token.ValidateAdminOrEmployee(), ctrl.CreateReimbursement)
	route.POST("/:id/realizations", token.ValidateAdminOrEmployee(), ctrl.CreateRealization)

	// laporan dan bukti dinas
	route.POST("/:id/report", token.ValidateAdminOrEmployee(), ctrl.CreateReport)
	route.POST("/:id/proofs", token.ValidateAdminOrEmployee(), ctrl.CreateProofs)
}
