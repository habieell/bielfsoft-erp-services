package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AttendanceRoute ...
func AttendanceRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AttendanceController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/attendance")

	route.GET("", token.ValidateAdminOrHROrFinance(), ctrl.GetAll)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.GET("/me", token.ValidateAll(), ctrl.Me)
	route.POST("/check-in", token.ValidateAll(), ctrl.CheckIn)
	route.POST("/:id/check-out", token.ValidateAll(), ctrl.CheckOut)
	route.PATCH("/:id/note", token.ValidateAll(), ctrl.UpdateNote)
}
