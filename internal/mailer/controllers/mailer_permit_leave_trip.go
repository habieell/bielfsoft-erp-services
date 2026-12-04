package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/mailer/models"
	"example.com/jkerp/erp/backend/internal/mailer/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// MailerPermitLeaveTripController ...
type MailerPermitLeaveTripController struct{}

// SendRequestNotification ...
func (MailerPermitLeaveTripController) SendRequestNotification(c *gin.Context) {
	var form payloads.RequestNotificationMailForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	detailURL, err := models.BuildDetailURL(form.Kind, form.SubmissionID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Invalid kind for detail URL", err)
		return
	}

	subject := strings.TrimSpace(form.Subject)
	if subject == "" {
		subject = fmt.Sprintf("[HRIS] %s membutuhkan persetujuan Anda", form.RequestLabel)
	}

	data := models.RequestEmailData{
		DetailURL:     detailURL,
		RequestLabel:  form.RequestLabel,
		TypeLabel:     form.TypeLabel,
		ApplicantName: form.ApplicantName,
		ApplicantNIP:  form.ApplicantNIP,
		Note:          form.Note,
	}

	getMailerModel().SendRequestNotificationAsync(subject, form.ReceiverEmail, form.Cc, data)

	utils.StandarizedResponse(c, false, http.StatusOK, "Request notification email queued", gin.H{
		"kind":          form.Kind,
		"submission_id": form.SubmissionID,
		"subject":       subject,
	})
}

// SendDecisionNotification ...
func (MailerPermitLeaveTripController) SendDecisionNotification(c *gin.Context) {
	var form payloads.DecisionNotificationMailForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	detailURL, err := models.BuildDetailURL(form.Kind, form.SubmissionID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Invalid kind for detail URL", err)
		return
	}

	subject := strings.TrimSpace(form.Subject)
	if subject == "" {
		subject = fmt.Sprintf("[HRIS] Status %s diperbarui menjadi %s", form.RequestLabel, form.StatusLabel)
	}

	data := models.DecisionEmailData{
		DetailURL:     detailURL,
		RequestLabel:  form.RequestLabel,
		TypeLabel:     form.TypeLabel,
		ApplicantName: form.ApplicantName,
		ApplicantNIP:  form.ApplicantNIP,
		StatusLabel:   form.StatusLabel,
		DecidedBy:     form.DecidedBy,
		DecidedAt:     form.DecidedAt,
		Note:          form.Note,
		ApproverNote:  form.ApproverNote,
	}

	getMailerModel().SendDecisionNotificationAsync(subject, form.ReceiverEmail, form.Cc, data)

	utils.StandarizedResponse(c, false, http.StatusOK, "Decision notification email queued", gin.H{
		"kind":          form.Kind,
		"submission_id": form.SubmissionID,
		"subject":       subject,
	})
}
