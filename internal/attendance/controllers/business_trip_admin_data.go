package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripAdminController ...
type BusinessTripAdminController struct{}

// businessTripAdminModel ...
var businessTripAdminModel *attmodels.BusinessTripAdminModel

// getBusinessTripAdminModel ...
func getBusinessTripAdminModel() *attmodels.BusinessTripAdminModel {
	if businessTripAdminModel == nil {
		businessTripAdminModel = attmodels.NewBusinessTripAdminModel()
	}
	return businessTripAdminModel
}

// parseUUIDQuery ...
func parseUUIDQuery(c *gin.Context, key string) (*uuid.UUID, error) {
	val := strings.TrimSpace(c.Query(key))
	if val == "" {
		return nil, nil
	}

	id, err := uuid.Parse(val)
	if err != nil {
		return nil, fmt.Errorf("%s tidak valid", key)
	}

	return &id, nil
}

// GetAll ...
func (h BusinessTripAdminController) GetAll(c *gin.Context) {
	q := parseBusinessTripQuery(c)

	requesterID, err := parseUUIDQuery(c, "requester_id")
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if requesterID != nil {
		q.UserID = requesterID
	}

	if q.UserID == nil {
		userID, err := parseUUIDQuery(c, "user_id")
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, err.Error(), err)
			return
		}
		if userID != nil {
			q.UserID = userID
		}
	}

	approverID, err := parseUUIDQuery(c, "approver_id")
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if approverID != nil {
		q.ApproverID = approverID
	}

	onlyPending := strings.TrimSpace(c.Query("only_pending"))
	if onlyPending == "1" || strings.EqualFold(onlyPending, "true") {
		q.OnlyPending = true
	}

	items, meta, err := getBusinessTripAdminModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil data dinas", meta, items)
}

// GetOne ...
func (h BusinessTripAdminController) GetOne(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	item, err := getBusinessTripAdminModel().GetOne(c.Request.Context(), reqID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripAdminController.GetOne err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil detail dinas", item)
}
