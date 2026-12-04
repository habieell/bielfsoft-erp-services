package controllers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripFinanceController ...
type BusinessTripFinanceController struct{}

// businessTripFinanceModel ...
var businessTripFinanceModel *attmodels.BusinessTripFinanceModel

// getBusinessTripFinanceModel ...
func getBusinessTripFinanceModel() *attmodels.BusinessTripFinanceModel {
	if businessTripFinanceModel == nil {
		businessTripFinanceModel = attmodels.NewBusinessTripFinanceModel(utils.Cache{R: db.GetRedis()})
	}
	return businessTripFinanceModel
}

// List ...
func (BusinessTripFinanceController) List(c *gin.Context) {
	listType := strings.ToLower(strings.TrimSpace(c.DefaultQuery("type", "request_me")))

	switch listType {
	case "request_me", "request", "pending":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attpayload.BusinessTripFinanceRequestQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Status = strings.TrimSpace(c.Query("status"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		onlyPendingStr := strings.TrimSpace(c.Query("only_pending"))
		if onlyPendingStr == "1" || strings.EqualFold(onlyPendingStr, "true") {
			q.OnlyPending = true
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinancePending(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar dinas finance: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar dinas finance", meta, items)
		return

	case "payment_queue", "queue":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attresp.BusinessTripFinancePaymentQueueQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinancePaymentQueue(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar uang jalan yang siap dibayar: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar uang jalan yang siap dibayar", meta, items)
		return

	case "realization_queue", "realization":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attpayload.BusinessTripFinanceRequestQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinanceRealizationQueue(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar advance yang perlu realisasi: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar advance yang perlu realisasi", meta, items)
		return

	case "realization_payment_queue", "realization_payment":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attresp.BusinessTripFinancePaymentQueueQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinanceRealizationPaymentQueue(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar realisasi yang perlu dibayar: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar realisasi yang perlu dibayar", meta, items)
		return

	case "reimbursement_queue", "reimbursement":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attpayload.BusinessTripFinanceRequestQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Status = strings.TrimSpace(c.Query("status"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinanceReimbursementQueue(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar reimbursement yang perlu disetujui: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar reimbursement yang perlu disetujui", meta, items)
		return

	case "reimbursement_payment_queue", "reimbursement_payment":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attresp.BusinessTripFinancePaymentQueueQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinanceReimbursementPaymentQueue(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil daftar reimbursement yang perlu dibayar: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil daftar reimbursement yang perlu dibayar", meta, items)
		return

	case "history":
		userID, ok := utils.GetUserID(c)
		if !ok || userID == uuid.Nil {
			utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
			return
		}

		var q attpayload.BusinessTripFinanceRequestQuery
		q.FinanceID = userID
		q.Search = strings.TrimSpace(c.Query("search"))
		q.Status = strings.TrimSpace(c.Query("status"))
		q.Sort = strings.TrimSpace(c.Query("sort"))
		q.Order = strings.TrimSpace(c.Query("order"))

		if s := strings.TrimSpace(c.Query("from_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.FromDate = &t
			}
		}
		if s := strings.TrimSpace(c.Query("to_date")); s != "" {
			if t, err := time.Parse("2006-01-02", s); err == nil {
				q.ToDate = &t
			}
		}

		rawPage := strings.TrimSpace(c.Query("page"))
		rawPerPage := strings.TrimSpace(c.Query("per_page"))

		if rawPage == "" && rawPerPage == "" {
			q.Page = 0
			q.PerPage = 0
		} else {
			if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
				q.Page = p
			} else {
				q.Page = 1
			}

			if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
				q.PerPage = pp
			} else {
				q.PerPage = 10
			}
		}

		items, meta, err := getBusinessTripFinanceModel().GetFinanceHistory(c.Request.Context(), q)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil riwayat dinas finance: %v", err), err)
			return
		}

		utils.PaginationResponse(c, false, http.StatusOK, "Berhasil mengambil riwayat dinas finance", meta, items)
		return

	default:
		utils.FailErr(c, http.StatusBadRequest, "type tidak valid", fmt.Errorf("invalid type"))
		return
	}
}

// GetOne ...
func (BusinessTripFinanceController) GetOne(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	item, err := getBusinessTripFinanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mengambil detail dinas: %v", err), err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil detail dinas", item)
}
