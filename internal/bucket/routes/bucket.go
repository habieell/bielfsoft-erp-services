package routes

import (
	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/internal/bucket/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

// BucketRoute ...
func BucketRoute(rg *gin.RouterGroup) {
	controllers := new(controllers.BucketController)
	token := new(middlewares.TokenAuthMiddleware)
	route := rg.Group("/bucket")

	// routes
	route.POST("/public/upload", token.ValidateAll(), controllers.UploadPublic)
	route.POST("/private/upload", token.ValidateAll(), controllers.UploadPrivate)
	route.GET("/private/presign", controllers.PresignPrivate)
	route.DELETE("/object/*key", token.ValidateAll(), controllers.DeleteObject)
}
