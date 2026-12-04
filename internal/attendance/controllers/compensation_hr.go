package controllers

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// CompensationHRController ...
type CompensationHRController struct{}

// GetAll ...
func (CompensationHRController) GetAll(c *gin.Context) {
	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := compensationQueryFromRequest(c)
	q.Scope = "hr"
	q.ActorID = &actorID

	items, meta, err := getCompensationEventModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve compensation events", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Compensation events retrieved successfully", meta, items)
}

// GetOne ...
func (CompensationHRController) GetOne(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid compensation event ID", nil)
		return
	}

	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getCompensationEventModel().GetOneForHR(c.Request.Context(), id, actorID)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Compensation event not found", nil)
			return
		}
		mapCompensationError(c, err, "Unable to retrieve compensation event")
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Compensation event retrieved successfully", item)
}

// Decision ...
func (CompensationHRController) Decision(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid compensation event ID", nil)
		return
	}

	var form attpayload.CompensationHRDecisionForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getCompensationEventModel().HRDecision(c.Request.Context(), actorID, id, form)
	if err != nil {
		mapCompensationError(c, err, "Gagal memproses approval HR")
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "HR decision saved successfully", item)

	action := strings.ToUpper(strings.TrimSpace(form.Action))
	rejectReason := strings.TrimSpace(utils.StringValue(form.RejectReason))

	if action == "APPROVE" {
		go attmodels.GetAttendanceMailer().SendCompensationDecisionMailToEmployee(context.Background(), item.ID, item.Status, "")
		go attmodels.GetAttendanceMailer().SendCompensationDecisionMailToOwner(context.Background(), item.ID, item.Status, "")
		return
	}

	if action == "REJECT" {
		go attmodels.GetAttendanceMailer().SendCompensationDecisionMailToEmployee(context.Background(), item.ID, item.Status, rejectReason)
		go attmodels.GetAttendanceMailer().SendCompensationDecisionMailToOwner(context.Background(), item.ID, item.Status, rejectReason)
	}
}
