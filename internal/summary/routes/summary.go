package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/summary/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// SummaryRoute ...
func SummaryRoute(rg *gin.RouterGroup) {
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/summary")

	userCtrl := new(controllers.UserSummaryController)
	companyCtrl := new(controllers.CompanySummaryController)
	attCtrl := new(controllers.AttendanceSummaryController)

	route.GET("/user", token.ValidateAdminOrHR(), userCtrl.Global)
	route.GET("/company", token.ValidateAdminOrHR(), companyCtrl.Get)

	route.GET("/attendance", token.ValidateAdminOrHROrFinance(), attCtrl.Global)
	route.GET("/attendance/me", token.ValidateAll(), attCtrl.Me)

	route.GET("/attendance/report", token.ValidateAdminOrHROrFinance(), attCtrl.Report)
}
