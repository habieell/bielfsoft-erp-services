package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// PermitRoute ...
func PermitRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.PermitController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/permit")

	route.GET("", token.ValidateAdminOrHR(), ctrl.GetAll)
	route.GET("/admin", token.ValidateAdminOrHR(), ctrl.Admin)
	route.GET("/:id", token.ValidateAll(), ctrl.GetOne)
	route.GET("/me", token.ValidateAll(), ctrl.Me)
	route.GET("/history", token.ValidateAll(), ctrl.History)
	route.GET("/request-me", token.ValidateAll(), ctrl.RequestMe)
	route.POST("", token.ValidateAll(), ctrl.Create)
	route.POST("/:id/approve", token.ValidateAll(), ctrl.Approve)
	route.POST("/:id/reject", token.ValidateAll(), ctrl.Reject)
}
