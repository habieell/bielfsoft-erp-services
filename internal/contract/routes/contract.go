package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/contract/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// ContractRoute ...
func ContractRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.ContractController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/contract")

	route.GET("", token.ValidateAdminOrHROrFinance(), controllers.GetAll)
	route.GET("/:id", token.ValidateAdminOrHROrFinance(), controllers.GetOne)
	route.GET("/me", token.ValidateAll(), controllers.GetAllByMe)
	route.GET("/me/:id", token.ValidateAll(), controllers.GetOneByMe)
	route.POST("", token.ValidateAdminOrHR(), controllers.Create)
	route.PATCH("/:id", token.ValidateAdminOrHR(), controllers.Update)
	route.DELETE("/:id", token.ValidateAdminOrHR(), controllers.Delete)
}
