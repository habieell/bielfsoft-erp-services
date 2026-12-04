package routes

import (
	"github.com/gin-gonic/gin"

	controllers "example.com/jkerp/erp/backend/internal/book/controllers"
	"example.com/jkerp/erp/backend/middlewares"
)

func BookMeetingRoomBookRoute(rg *gin.RouterGroup) {
	controller := new(controllers.MeetingRoomBookController)
	token := new(middlewares.TokenAuthMiddleware)

	route := rg.Group("/book/meeting-room/bookings")

	route.GET("", token.ValidateAll(), controller.GetMonthlyBookings)
	route.GET("/:id", token.ValidateAll(), controller.GetOneBooking)
	route.POST("", token.ValidateAll(), controller.CreateBooking)
	route.PATCH("/:id", token.ValidateAll(), controller.UpdateBooking)
	route.DELETE("/:id", token.ValidateAll(), controller.DeleteBooking)
}
