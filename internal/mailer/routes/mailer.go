package routes

import (
	"github.com/gin-gonic/gin"

	controllers "example.com/jkerp/erp/backend/internal/mailer/controllers"
)

// MailerRoute ...
func MailerRoute(rg *gin.RouterGroup) {
	sharedController := new(controllers.MailerController)
	permitLeaveTripController := new(controllers.MailerPermitLeaveTripController)
	compensationController := new(controllers.MailerCompensationController)

	route := rg.Group("/mailer")

	route.POST("/test", sharedController.Test)

	route.POST("/request-notification", permitLeaveTripController.SendRequestNotification)
	route.POST("/decision-notification", permitLeaveTripController.SendDecisionNotification)

	route.POST("/compensation/request-notification", compensationController.SendRequestNotification)
	route.POST("/compensation/decision-notification", compensationController.SendDecisionNotification)
}
