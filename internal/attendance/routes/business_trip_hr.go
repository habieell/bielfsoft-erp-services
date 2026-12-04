package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// BusinessTripHRRoute ...
func BusinessTripHRRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.BusinessTripHRController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/business-trip/hr")

	// information
	route.GET("/request-me", token.ValidateAdminOrHR(), ctrl.RequestMe)
	route.GET("/history", token.ValidateAdminOrHR(), ctrl.History)
	route.GET("/:id", token.ValidateAdminOrHR(), ctrl.GetOne)

	// submission
	route.POST("/:id/approve", token.ValidateAdminOrHR(), ctrl.Approve)
	route.POST("/:id/reject", token.ValidateAdminOrHR(), ctrl.Reject)
	route.PUT("/:id/destination", token.ValidateAdminOrHR(), ctrl.UpdateDestination)
}
