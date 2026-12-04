package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"example.com/jkerp/erp/backend/db"
	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

var compensationEventModel *attmodels.CompensationEventModel

// getCompensationEventModel ...
func getCompensationEventModel() *attmodels.CompensationEventModel {
	if compensationEventModel == nil {
		compensationEventModel = attmodels.NewCompensationEventModel(utils.Cache{R: db.GetRedis()})
	}
	return compensationEventModel
}

// compensationQueryFromRequest ...
func compensationQueryFromRequest(c *gin.Context) attresp.CompensationEventQuery {
	q := attresp.CompensationEventQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
		Status: strings.TrimSpace(c.Query("status")),
	}

	if oid := strings.TrimSpace(c.Query("office_id")); oid != "" {
		if id, err := uuid.Parse(oid); err == nil {
			q.OfficeID = &id
		}
	}

	if s := strings.TrimSpace(c.Query("from")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.FromDate = &t
		}
	}

	if s := strings.TrimSpace(c.Query("to")); s != "" {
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

	return q
}

// mapCompensationError ...
func mapCompensationError(c *gin.Context, err error, fallback string) {
	if err == nil {
		return
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Constraint {
		case "uq_comp_mem_event_user":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "User yang sama tidak boleh dimasukkan lebih dari satu kali dalam satu compensation event", gin.H{
				"constraint": pqErr.Constraint,
				"detail":     "Setiap user hanya boleh muncul 1 kali di dalam array members untuk 1 pengajuan compensation",
			})
			return
		case "uq_comp_ed":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Terdapat event_dates yang duplikat dalam pengajuan", gin.H{
				"constraint": pqErr.Constraint,
				"detail":     "Setiap tanggal event hanya boleh muncul 1 kali di event_dates",
			})
			return
		case "uq_comp_mdate":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Terdapat kombinasi member dan event_date yang duplikat", gin.H{
				"constraint": pqErr.Constraint,
				"detail":     "Untuk setiap user, 1 event_date hanya boleh diinput 1 kali",
			})
			return
		case "uq_comp_cd":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Terdapat compensation date yang duplikat pada event date yang sama", gin.H{
				"constraint": pqErr.Constraint,
				"detail":     "Untuk 1 member pada 1 event date, tanggal kompensasi tidak boleh sama",
			})
			return
		}
	}

	var userNotFoundErr attmodels.UserNotFoundError
	if errors.As(err, &userNotFoundErr) {
		utils.StandarizedResponse(c, true, http.StatusNotFound, fmt.Sprintf("User dengan id %s tidak ditemukan", userNotFoundErr.UserID.String()), gin.H{
			"user_id": userNotFoundErr.UserID.String(),
		})
		return
	}

	var dateNotUsableErr attmodels.DateNotUsableError
	if errors.As(err, &dateNotUsableErr) {
		dateText := dateNotUsableErr.Date.Format("2006-01-02")

		switch dateNotUsableErr.Reason {
		case "already_checked_in":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, fmt.Sprintf("Tanggal kompensasi %s tidak bisa digunakan karena user sudah check-in pada tanggal tersebut", dateText), gin.H{
				"date":   dateText,
				"reason": "already_checked_in",
			})
			return
		case "already_used_by_other_type":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, fmt.Sprintf("Tanggal kompensasi %s tidak bisa digunakan karena sudah dipakai oleh attendance jenis lain", dateText), gin.H{
				"date":   dateText,
				"reason": "already_used_by_other_type",
			})
			return
		case "already_used_by_other_compensation":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, fmt.Sprintf("Tanggal kompensasi %s tidak bisa digunakan karena sudah dipakai oleh kompensasi lain", dateText), gin.H{
				"date":   dateText,
				"reason": "already_used_by_other_compensation",
			})
			return
		default:
			utils.StandarizedResponse(c, true, http.StatusBadRequest, fmt.Sprintf("Tanggal kompensasi %s tidak bisa digunakan", dateText), gin.H{
				"date":   dateText,
				"reason": dateNotUsableErr.Reason,
			})
			return
		}
	}

	switch err.Error() {
	case "invalid_id":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID tidak valid", nil)
	case "not_found":
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Compensation event tidak ditemukan", nil)
	case "office_not_found":
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Office tidak ditemukan", nil)
	case "user_not_found":
		utils.StandarizedResponse(c, true, http.StatusNotFound, "User tidak ditemukan", nil)
	case "locked_event":
		utils.StandarizedResponse(c, true, http.StatusForbidden, "Event tidak bisa diubah karena tanggal event terakhir sudah lewat", gin.H{
			"detail": "Perubahan hanya bisa dilakukan selama event date terakhir belum lewat",
		})
	case "unauthorized_compensation_event":
		utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda tidak berhak mengakses atau memproses compensation event ini", nil)
	case "event_not_editable_in_current_status":
		utils.StandarizedResponse(c, true, http.StatusConflict, "Event tidak bisa diubah pada status saat ini", gin.H{
			"detail": "Silakan cek status event sebelum melakukan perubahan",
		})
	case "event_not_deletable_in_current_status":
		utils.StandarizedResponse(c, true, http.StatusConflict, "Event tidak bisa dihapus pada status saat ini", gin.H{
			"detail": "Silakan cek status event sebelum menghapus data",
		})
	case "reject_reason_required":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Alasan reject wajib diisi", nil)
	case "invalid_payload":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Payload tidak valid. Periksa kembali office_id, name, event_dates, members, dan dates", gin.H{
			"detail": "Pastikan semua field wajib terisi dan struktur payload sesuai",
		})
	case "invalid_event_basis":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Basis event tidak valid. Nilai yang diperbolehkan hanya DAY atau HOUR", nil)
	case "invalid_event_time":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Jam event wajib diisi jika event_basis adalah HOUR", nil)
	case "event_date_not_found":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Ada event_date pada member yang tidak terdaftar di event_dates", gin.H{
			"detail": "Semua dates milik member harus ada di event_dates utama",
		})
	case "duplicate_member_user":
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "User yang sama tidak boleh dimasukkan lebih dari satu kali dalam satu compensation event", gin.H{
			"detail": "Gabungkan role atau jabatan user tersebut dalam 1 item member jika memang orangnya sama",
		})
	default:
		utils.FailErr(c, http.StatusInternalServerError, fallback, err)
	}
}
