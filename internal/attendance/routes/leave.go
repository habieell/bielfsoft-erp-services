package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// LeaveRoute ...
func LeaveRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.LeaveController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/leave")

	route.GET("", token.ValidateAdminOrHR(), ctrl.GetAll)
	route.GET("/admin", token.ValidateAdminOrHR(), ctrl.Admin)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.GET("/me", token.ValidateAll(), ctrl.Me)
	route.GET("/request-me", token.ValidateAll(), ctrl.RequestMe)
	route.GET("/history", token.ValidateAll(), ctrl.History)
	route.POST("", token.ValidateAll(), ctrl.Create)
	route.POST("/:id/approve", token.ValidateAll(), ctrl.Approve)
	route.POST("/:id/reject", token.ValidateAll(), ctrl.Reject)
}
