package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/contract/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// ContractComponentRoute ...
func ContractComponentRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.ContractComponentController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/contract-component")

	route.GET("", token.ValidateAdminOrHROrFinance(), controllers.GetAll)
	route.GET("/me/:id", token.ValidateAll(), controllers.GetAllByMe)
	route.GET("/:id", token.ValidateAdminOrHROrFinance(), controllers.GetOne)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
