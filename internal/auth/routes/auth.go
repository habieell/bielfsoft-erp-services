package routes

import (
	"github.com/gin-gonic/gin"
	controllers "example.com/jkerp/erp/backend/internal/auth/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AuthRoute ...
func AuthRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.AuthController)

	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/auth")

	route.POST("/login", controllers.Login)
	route.POST("/refresh", controllers.Refresh)
	route.POST("/logout", controllers.Logout)
	route.POST("/change-password", token.ValidateAll(), controllers.ChangePassword)
	route.PATCH("/:id/active", token.ValidateAdminOrHR(), controllers.UpdateActiveStatus)
}
