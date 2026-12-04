package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/mailer/models"
	"example.com/jkerp/erp/backend/internal/mailer/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// MailerController ...
type MailerController struct{}

// getMailerModel ...
var mailerModel *models.MailerModel

// getMailerModel ...
func getMailerModel() *models.MailerModel {
	if mailerModel == nil {
		mailerModel = new(models.MailerModel)
	}
	return mailerModel
}

// Test ...
func (MailerController) Test(c *gin.Context) {
	var form payloads.MailerTestForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if err := getMailerModel().SendTest(form.Type, form.Subject, form.ReceiverEmail, form.Cc); err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Unable to send email", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Email sent successfully", gin.H{
		"type":           form.Type,
		"subject":        form.Subject,
		"receiver_email": form.ReceiverEmail,
		"cc":             form.Cc,
	})
}
