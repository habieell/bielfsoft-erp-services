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

// CompensationEmployeeController ...
type CompensationEmployeeController struct{}

// GetAll ...
func (CompensationEmployeeController) GetAll(c *gin.Context) {
	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := compensationQueryFromRequest(c)
	q.Scope = "employee"
	q.ActorID = &actorID

	items, meta, err := getCompensationEventModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve compensation events", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Compensation events retrieved successfully", meta, items)
}

// GetOne ...
func (CompensationEmployeeController) GetOne(c *gin.Context) {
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

	item, err := getCompensationEventModel().GetOneForEmployee(c.Request.Context(), id, actorID)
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

// Create ...
func (CompensationEmployeeController) Create(c *gin.Context) {
	var form attpayload.CompensationEmployeeCreateForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getCompensationEventModel().CreateByEmployee(c.Request.Context(), actorID, form)
	if err != nil {
		mapCompensationError(c, err, "Gagal membuat compensation event")
		return
	}

	utils.StandarizedResponse(c, false, http.StatusCreated, "Compensation event created successfully", item)

	go attmodels.GetAttendanceMailer().SendCompensationRequestMail(context.Background(), item.ID)
}

// Update ...
func (CompensationEmployeeController) Update(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid compensation event ID", nil)
		return
	}

	var form attpayload.CompensationEmployeeUpdateForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getCompensationEventModel().UpdateByEmployee(c.Request.Context(), actorID, id, form)
	if err != nil {
		mapCompensationError(c, err, "Gagal mengubah compensation event")
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Compensation event updated successfully", item)
}

// Delete ...
func (CompensationEmployeeController) Delete(c *gin.Context) {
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

	err = getCompensationEventModel().DeleteByEmployee(c.Request.Context(), actorID, id)
	if err != nil {
		mapCompensationError(c, err, "Gagal menghapus compensation event")
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Compensation event deleted successfully", gin.H{"id": id})
}
