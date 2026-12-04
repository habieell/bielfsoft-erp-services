package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AttendanceCorrectionRoute ...
func AttendanceCorrectionRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AttendanceCorrectionController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/attendance-correction")

	route.GET("", token.ValidateAdminOrHR(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.GET("/me", token.ValidateAll(), ctrl.Me)
	route.POST("", token.ValidateEmployee(), ctrl.Create)
	route.POST("/:id/approve", token.ValidateAdminOrHR(), ctrl.Approve)
	route.POST("/:id/reject", token.ValidateAdminOrHR(), ctrl.Reject)
}
