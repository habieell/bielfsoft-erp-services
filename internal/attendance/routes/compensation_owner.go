package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/attendance/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

func CompensationOwnerRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.CompensationOwnerController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/compensation-owner")
	route.GET("", token.ValidateOwner(), ctrl.GetAll)
	route.GET("/:id", token.ValidateOwner(), ctrl.GetOne)
	route.PATCH("/:id/decision", token.ValidateOwner(), ctrl.Decision)
}
