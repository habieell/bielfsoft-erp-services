package routes

import (
	"github.com/gin-gonic/gin"

	controllers "example.com/jkerp/erp/backend/internal/activity_log/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// ActivityLogRoute ...
func ActivityLogRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.ActivityLogController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/activity-log")

	route.GET("", token.ValidateAdminOrHR(), controllers.GetAll)
	route.GET("/me", token.ValidateAll(), controllers.GetMyLogs)
	route.GET("/:id", token.ValidateAll(), controllers.GetOne)
}
