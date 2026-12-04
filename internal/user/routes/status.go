package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/user/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// StatusRoute ...
func StatusRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.StatusController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/status")

	route.GET("", token.ValidateAdminOrHROrFinance(), controllers.GetAll)
	route.GET("/:id", token.ValidateAdminOrHROrFinance(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
