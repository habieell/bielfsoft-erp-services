package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

func CompensationEmployeeRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.CompensationEmployeeController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/compensation-employee")
	route.GET("", token.ValidateEmployee(), ctrl.GetAll)
	route.GET("/:id", token.ValidateEmployee(), ctrl.GetOne)
	route.POST("", token.ValidateEmployee(), ctrl.Create)
	route.PUT("/:id", token.ValidateEmployee(), ctrl.Update)
	route.DELETE("/:id", token.ValidateEmployee(), ctrl.Delete)
}
