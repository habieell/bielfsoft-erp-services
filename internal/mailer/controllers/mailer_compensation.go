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

// MailerCompensationController ...
type MailerCompensationController struct{}

// SendRequestNotification ...
func (MailerCompensationController) SendRequestNotification(c *gin.Context) {
	var form payloads.CompensationRequestNotificationMailForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	urls, err := models.BuildCompensationDetailURLs(form.SubmissionID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Invalid submission_id for detail URL", err)
		return
	}

	recipientContext := strings.ToUpper(strings.TrimSpace(form.RecipientContext))
	detailURL := urls.EmployeeURL
	if recipientContext == "OWNER" {
		detailURL = urls.OwnerURL
	}
	if recipientContext == "HR" {
		detailURL = urls.HRURL
	}

	subject := strings.TrimSpace(form.Subject)
	if subject == "" {
		subject = "[HRIS] Pengajuan Compensation membutuhkan persetujuan Anda"
	}

	requestLabel := strings.TrimSpace(form.RequestLabel)
	if requestLabel == "" {
		requestLabel = "Compensation"
	}

	data := models.CompensationRequestEmailData{
		DetailURL:       detailURL,
		RequestLabel:    requestLabel,
		ApplicantName:   form.ApplicantName,
		ApplicantNIP:    form.ApplicantNIP,
		EventName:       form.EventName,
		OfficeName:      form.OfficeName,
		EventDatesLabel: form.EventDatesLabel,
		MemberCount:     form.MemberCount,
		Note:            form.Note,
	}

	getMailerModel().SendCompensationRequestNotificationAsync(subject, form.ReceiverEmail, form.Cc, data)

	utils.StandarizedResponse(c, false, http.StatusOK, "Compensation request notification email queued", gin.H{
		"submission_id": form.SubmissionID,
		"subject":       subject,
	})
}

// SendDecisionNotification ...
func (MailerCompensationController) SendDecisionNotification(c *gin.Context) {
	var form payloads.CompensationDecisionNotificationMailForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	urls, err := models.BuildCompensationDetailURLs(form.SubmissionID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Invalid submission_id for detail URL", err)
		return
	}

	recipientContext := strings.ToUpper(strings.TrimSpace(form.RecipientContext))
	detailURL := urls.EmployeeURL
	if recipientContext == "OWNER" {
		detailURL = urls.OwnerURL
	}
	if recipientContext == "HR" {
		detailURL = urls.HRURL
	}

	subject := strings.TrimSpace(form.Subject)
	if subject == "" {
		subject = fmt.Sprintf("[HRIS] Status Compensation diperbarui menjadi %s", form.StatusLabel)
	}

	requestLabel := strings.TrimSpace(form.RequestLabel)
	if requestLabel == "" {
		requestLabel = "Compensation"
	}

	data := models.CompensationDecisionEmailData{
		DetailURL:       detailURL,
		RequestLabel:    requestLabel,
		ApplicantName:   form.ApplicantName,
		ApplicantNIP:    form.ApplicantNIP,
		EventName:       form.EventName,
		OfficeName:      form.OfficeName,
		EventDatesLabel: form.EventDatesLabel,
		MemberCount:     form.MemberCount,
		StatusLabel:     form.StatusLabel,
		DecidedBy:       form.DecidedBy,
		DecidedAt:       form.DecidedAt,
		Note:            form.Note,
		ApproverNote:    form.ApproverNote,
	}

	getMailerModel().SendCompensationDecisionNotificationAsync(subject, form.ReceiverEmail, form.Cc, data)

	utils.StandarizedResponse(c, false, http.StatusOK, "Compensation decision notification email queued", gin.H{
		"submission_id": form.SubmissionID,
		"subject":       subject,
	})
}
