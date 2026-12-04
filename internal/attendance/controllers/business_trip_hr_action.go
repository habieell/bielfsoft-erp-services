package controllers

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// Approve ...
func (h BusinessTripHRController) Approve(c *gin.Context) {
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

	var form attpayload.BusinessTripHRApproveForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getBusinessTripHRModel().HRApprove(
		c.Request.Context(),
		reqID,
		userID,
		note,
		strings.TrimSpace(form.DriverUserID),
		strings.TrimSpace(form.VehiclePlate),
	)
	if err != nil {
		fmt.Println("BusinessTripHRController.Approve err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak menyetujui dinas ini", err)
		case "already_final":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas sudah final", err)
		case "not_pending":
			utils.FailErr(c, http.StatusBadRequest, "Dinas tidak dalam status menunggu persetujuan", err)
		case "vehicle_info_required":
			utils.FailErr(c, http.StatusBadRequest, "Data kendaraan dan driver wajib diisi sebelum menyetujui dinas", err)
		case "invalid_driver_user":
			utils.FailErr(c, http.StatusBadRequest, "Driver tidak valid", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pengajuan dinas berhasil disetujui", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionApprove,
		&reqID,
		"",
		"Berhasil menyetujui pengajuan dinas (HR)",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), reqID, userID, "APPROVED", note)
}

// Reject ...
func (h BusinessTripHRController) Reject(c *gin.Context) {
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

	var form attpayload.BusinessTripHRRejectForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}
	note := strings.TrimSpace(form.Note)
	if note == "" {
		utils.FailErr(c, http.StatusBadRequest, "Catatan penolakan wajib diisi", fmt.Errorf("reject note is empty"))
		return
	}

	item, err := getBusinessTripHRModel().HRReject(c.Request.Context(), reqID, userID, note)
	if err != nil {
		fmt.Println("BusinessTripHRController.Reject err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak menolak dinas ini", err)
		case "already_final":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas sudah final", err)
		case "not_pending":
			utils.FailErr(c, http.StatusBadRequest, "Dinas tidak dalam status menunggu persetujuan", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pengajuan dinas berhasil ditolak", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionReject,
		&reqID,
		"",
		"Berhasil menolak pengajuan dinas (HR)",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), reqID, userID, "REJECTED", note)
}

// UpdateDestination ...
func (h BusinessTripHRController) UpdateDestination(c *gin.Context) {
	idStr := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(idStr)
	if err != nil || reqID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	var form attpayload.BusinessTripHRUpdatePlanForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	item, err := getBusinessTripHRModel().UpdateDestination(
		c.Request.Context(),
		reqID,
		strings.TrimSpace(form.Destination),
		strings.TrimSpace(form.TripNote),
	)
	if err != nil {
		fmt.Println("BusinessTripHRController.UpdateDestination err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "already_final":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas sudah final", err)
		case "trip_already_finished":
			utils.FailErr(c, http.StatusBadRequest, "Dinas sudah selesai, destinasi tidak dapat diubah", err)
		case "destination_required":
			utils.FailErr(c, http.StatusBadRequest, "Destinasi dinas wajib diisi", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Destinasi dinas berhasil diperbarui", item)
}
