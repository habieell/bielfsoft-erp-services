package routes

import (
	"github.com/gin-gonic/gin"

	controllers "example.com/jkerp/erp/backend/internal/company/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// CompanyRoute ...
func CompanyRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.CompanyController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/company")

	// routes
	route.GET("", token.ValidateAdminOrHROrFinance(), controllers.GetAll)
	route.GET("/:id", token.ValidateAdminOrHROrFinance(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
