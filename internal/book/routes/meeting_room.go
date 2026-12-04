package routes

import (
	"github.com/gin-gonic/gin"

	controllers "example.com/jkerp/erp/backend/internal/book/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

func BookMeetingRoomRoute(rg *gin.RouterGroup) {
	controller := new(controllers.MeetingRoomController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/book/meeting-room")

	route.GET("/rooms", token.ValidateAll(), controller.GetAllRooms)
	route.GET("/rooms/:id", token.ValidateAll(), controller.GetOneRoom)
	route.POST("/rooms", token.ValidateAdminOrHR(), controller.CreateRoom)
	route.PUT("/rooms/:id", token.ValidateAdminOrHR(), controller.UpdateRoom)
	route.DELETE("/rooms/:id", token.ValidateAdminOrHR(), controller.DeleteRoom)
}
