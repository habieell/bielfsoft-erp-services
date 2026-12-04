package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/assets/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// AssetSummaryRoute ...
func AssetSummaryRoute(rg *gin.RouterGroup) {
	ctrl := new(controllers.AssetSummaryController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/asset-summary")

	route.GET("/company", token.ValidateAll(), ctrl.GetCompanySummary)
	route.GET("/office", token.ValidateAll(), ctrl.GetOfficeSummary)
}
