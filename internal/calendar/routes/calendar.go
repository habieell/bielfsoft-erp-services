package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/calendar/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// CalendarRoute ...
func CalendarRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.CalendarController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/calendar")

	route.GET("/years", token.ValidateAll(), ctrl.ListYears)
	route.GET("/days", token.ValidateAll(), ctrl.ListDays)
	route.GET("/days/:date", token.ValidateAll(), ctrl.GetDay)
	route.POST("/years/:year/generate", token.ValidateAdminOrHR(), ctrl.GenerateYear)
	route.PATCH("/days/:date", token.ValidateAdminOrHR(), ctrl.UpdateDay)
	route.PATCH("/days/bulk", token.ValidateAdminOrHR(), ctrl.BulkUpdateDays)
	route.DELETE("/days/:date", token.ValidateAdminOrHR(), ctrl.DeleteDay)
}
