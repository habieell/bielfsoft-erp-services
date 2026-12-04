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

// BusinessTripEmployeeController ...
type BusinessTripEmployeeController struct{}

// businessTripEmployeeModel ...
var businessTripEmployeeModel *attmodels.BusinessTripEmployeeModel

// getBusinessTripEmployeeModel ...
func getBusinessTripEmployeeModel() *attmodels.BusinessTripEmployeeModel {
	if businessTripEmployeeModel == nil {
		businessTripEmployeeModel = attmodels.NewBusinessTripEmployeeModel(utils.Cache{R: db.GetRedis()})
	}
	return businessTripEmployeeModel
}

// Me ...
func (h BusinessTripEmployeeController) Me(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripEmployeeQuery(c)
	q.UserID = &userID

	items, meta, err := getBusinessTripEmployeeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Me err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil data dinas", meta, items)
}

// RequestMe ...
func (h BusinessTripEmployeeController) RequestMe(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripEmployeeQuery(c)
	q.ApproverID = &userID
	q.OnlyPending = true

	items, meta, err := getBusinessTripEmployeeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.RequestMe err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil data dinas", meta, items)
}

// History ...
func (h BusinessTripEmployeeController) History(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripEmployeeQuery(c)
	q.UserID = &userID

	items, meta, err := getBusinessTripEmployeeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.History err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil riwayat dinas", meta, items)
}

// GetOne ...
func (h BusinessTripEmployeeController) GetOne(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	item, err := getBusinessTripEmployeeModel().GetOne(c.Request.Context(), reqID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripEmployeeController.GetOne err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil detail dinas", item)
}

// Expenses ...
func (h BusinessTripEmployeeController) Expenses(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	items, err := getBusinessTripEmployeeModel().GetExpensesByRequest(c.Request.Context(), reqID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripEmployeeController.Expenses err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil data biaya dinas", items)
}

// ReimbursementsByRequest ...
func (h BusinessTripEmployeeController) ReimbursementsByRequest(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	items, err := getBusinessTripEmployeeModel().GetReimbursementsByRequestWithTrip(c.Request.Context(), reqID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripEmployeeController.ReimbursementsByRequest err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil data reimbursment dinas", items)
}

// MyReimbursements ...
func (h BusinessTripEmployeeController) MyReimbursements(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	q := parseBusinessTripReimbursementQuery(c)

	items, meta, err := getBusinessTripEmployeeModel().GetMyReimbursementsWithTrip(c.Request.Context(), userID, q)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.MyReimbursements err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar reimbursment dinas", meta, items)
}

// GetReimbursement ...
func (h BusinessTripEmployeeController) GetReimbursement(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	idStr := strings.TrimSpace(c.Param("reimbursement_id"))
	reimbID, err := uuid.Parse(idStr)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID reimbursment tidak valid", err)
		return
	}

	item, err := getBusinessTripEmployeeModel().GetReimbursementWithTripByID(c.Request.Context(), reimbID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.FailErr(c, http.StatusNotFound, "Data reimbursment tidak ditemukan", err)
			return
		}
		fmt.Println("BusinessTripEmployeeController.GetReimbursement err:", err)
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil detail reimbursment dinas", item)
}
