package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/middlewares"

	controllers "example.com/jkerp/erp/backend/internal/user/controllers"
)

// UserRoute ...
func UserRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.UserController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/user")

	route.GET("", token.ValidateAdminOrHROrFinance(), controllers.GetAll)
	route.GET("/:id", token.ValidateAdminOrHROrFinance(), controllers.GetOne)
	route.GET("/by-employee", token.ValidateAll(), controllers.GetAllByEmployee)
	route.GET("/me", token.ValidateAll(), controllers.Me)
	route.POST("", controllers.Create)
	route.PATCH("/me", token.ValidateAll(), controllers.UpdateMe)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
