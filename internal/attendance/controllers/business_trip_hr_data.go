package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripHRController ...
type BusinessTripHRController struct{}

// businessTripHRModel ...
var businessTripHRModel *attmodels.BusinessTripHRModel

// getBusinessTripHRModel ...
func getBusinessTripHRModel() *attmodels.BusinessTripHRModel {
	if businessTripHRModel == nil {
		businessTripHRModel = attmodels.NewBusinessTripHRModel(utils.Cache{R: db.GetRedis()})
	}
	return businessTripHRModel
}

// RequestMe ...
func (h BusinessTripHRController) RequestMe(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripQuery(c)
	q.ApproverID = &userID

	onlyPending := strings.TrimSpace(c.Query("only_pending"))
	if onlyPending == "1" || strings.EqualFold(onlyPending, "true") {
		q.OnlyPending = true
	}

	items, meta, err := getBusinessTripHRModel().GetAll(c.Request.Context(), q)
	if err != nil {
		fmt.Println("BusinessTripHRController.RequestMe err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil data dinas", meta, items)
}

// History ...
func (h BusinessTripHRController) History(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripQuery(c)
	q.ApproverID = &userID
	q.OnlyPending = false

	items, meta, err := getBusinessTripHRModel().GetAll(c.Request.Context(), q)
	if err != nil {
		fmt.Println("BusinessTripHRController.History err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil riwayat dinas", meta, items)
}

// GetOne ...
func (h BusinessTripHRController) GetOne(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	item, err := getBusinessTripHRModel().GetOne(c.Request.Context(), reqID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripHRController.GetOne err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil detail dinas", item)
}
