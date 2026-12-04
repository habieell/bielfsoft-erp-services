package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// Create ...
func (h BusinessTripEmployeeController) Create(c *gin.Context) {
	userID, ok := getUserIDOrFail(c)
	if !ok {
		return
	}

	var form attpayload.BusinessTripEmployeeCreateForm
	if err := c.ShouldBind(&form); err != nil {
		fmt.Println("BusinessTripEmployeeController.Create bind err:", err)
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	startDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.StartDate))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal mulai tidak valid", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.EndDate))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal selesai tidak valid", err)
		return
	}

	if endDate.Before(startDate) {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal selesai tidak boleh lebih awal dari tanggal mulai", errors.New("end_date before start_date"))
		return
	}

	startDT, startNorm, err := parseDateTime(startDate, form.StartTime)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Jam mulai tidak valid", err)
		return
	}

	endDT, endNorm, err := parseDateTime(endDate, form.EndTime)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Jam selesai tidak valid", err)
		return
	}

	if endDT.Before(startDT) || endDT.Equal(startDT) {
		utils.FailErr(c, http.StatusBadRequest, "Waktu selesai harus lebih besar dari waktu mulai", errors.New("end_datetime must be after start_datetime"))
		return
	}

	minutes := int(endDT.Sub(startDT).Minutes())
	if minutes <= 0 {
		utils.FailErr(c, http.StatusBadRequest, "Durasi dinas tidak valid", errors.New("minutes <= 0"))
		return
	}

	var typeID *uuid.UUID
	if s := strings.TrimSpace(form.TypeID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Tipe dinas tidak valid", err)
			return
		}
		typeID = &id
	}

	var driverID *uuid.UUID
	if s := strings.TrimSpace(form.DriverUserID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Driver tidak valid", err)
			return
		}
		driverID = &id
	}

	var picID *uuid.UUID
	if s := strings.TrimSpace(form.PICUserID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "PIC tidak valid", err)
			return
		}
		picID = &id
	}

	memberIDs := make([]uuid.UUID, 0, len(form.MemberIDs))
	for _, mid := range form.MemberIDs {
		if strings.TrimSpace(mid) == "" {
			continue
		}
		id, err := uuid.Parse(strings.TrimSpace(mid))
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Anggota dinas tidak valid", err)
			return
		}
		memberIDs = append(memberIDs, id)
	}

	requiresCompanyVehicle := false
	if s := strings.TrimSpace(form.RequiresCompanyVehicle); s != "" {
		requiresCompanyVehicle = strings.EqualFold(s, "true") || s == "1"
	}

	var startTime *string
	if s := strings.TrimSpace(startNorm); s != "" {
		startTime = &s
	}

	var endTime *string
	if s := strings.TrimSpace(endNorm); s != "" {
		endTime = &s
	}

	advItems := make([]attpayload.BusinessTripAdvanceItemParam, 0, len(form.AdvanceItems))
	for _, it := range form.AdvanceItems {
		label := strings.TrimSpace(it.Label)
		if label == "" {
			continue
		}
		if it.Amount <= 0 {
			utils.FailErr(c, http.StatusBadRequest, "Detail uang jalan wajib diisi", fmt.Errorf("invalid advance amount for label %s", it.Label))
			return
		}
		advItems = append(advItems, attpayload.BusinessTripAdvanceItemParam{
			Label:  label,
			Amount: it.Amount,
		})
	}

	if form.NeedsCashAdvance && len(advItems) == 0 {
		if err := c.Request.ParseMultipartForm(32 << 20); err == nil {
			if mf := c.Request.MultipartForm; mf != nil {
				type rawItem struct {
					Label  string
					Amount string
				}
				tmp := map[string]*rawItem{}

				for key, vals := range mf.Value {
					if !strings.HasPrefix(key, "advance_items[") {
						continue
					}
					if len(vals) == 0 {
						continue
					}

					rest := key[len("advance_items["):]
					i := strings.Index(rest, "]")
					if i < 0 || i+2 > len(rest) {
						continue
					}

					indexKey := rest[:i]
					field := strings.TrimPrefix(rest[i+1:], ".")

					item := tmp[indexKey]
					if item == nil {
						item = &rawItem{}
						tmp[indexKey] = item
					}

					switch field {
					case "label":
						item.Label = vals[0]
					case "amount":
						item.Amount = vals[0]
					}
				}

				for _, v := range tmp {
					label := strings.TrimSpace(v.Label)
					if label == "" {
						continue
					}
					amtStr := strings.TrimSpace(v.Amount)
					if amtStr == "" {
						continue
					}
					amt, err := strconv.ParseFloat(amtStr, 64)
					if err != nil || amt <= 0 {
						utils.FailErr(c, http.StatusBadRequest, "Detail uang jalan wajib diisi", fmt.Errorf("invalid advance amount: %v", err))
						return
					}
					advItems = append(advItems, attpayload.BusinessTripAdvanceItemParam{
						Label:  label,
						Amount: amt,
					})
				}
			}
		}
	}

	if form.NeedsCashAdvance && len(advItems) == 0 {
		utils.FailErr(c, http.StatusBadRequest, "Detail uang jalan wajib diisi", errors.New("advance_items empty"))
		return
	}

	reqAttachments, err := parseRequestAttachmentsFromForm(c, startDate)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Create attachments err:", err)
		utils.FailErr(c, http.StatusInternalServerError, "Gagal mengunggah lampiran dinas", err)
		return
	}

	params := attpayload.BusinessTripEmployeeCreateParams{
		RequesterID:            userID,
		TypeID:                 typeID,
		StartDate:              startDate,
		EndDate:                endDate,
		StartTime:              startTime,
		EndTime:                endTime,
		Minutes:                minutes,
		Note:                   strings.TrimSpace(form.Note),
		Destination:            strings.TrimSpace(form.Destination),
		RequiresCompanyVehicle: requiresCompanyVehicle,
		DriverUserID:           driverID,
		Transport:              strings.TrimSpace(form.Transport),
		VehiclePlate:           strings.TrimSpace(form.VehiclePlate),
		TripNote:               strings.TrimSpace(form.TripNote),
		NeedsCashAdvance:       form.NeedsCashAdvance,
		CashAdvanceAmount:      form.CashAdvanceAmount,
		CashAdvanceNote:        strings.TrimSpace(form.CashAdvanceNote),
		AdvanceItems:           advItems,
		PicUserID:              picID,
		MemberIDs:              memberIDs,
		Attachments:            reqAttachments,
	}

	item, err := getBusinessTripEmployeeModel().Create(c.Request.Context(), params)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Create err:", err)

		lower := strings.ToLower(err.Error())
		switch {
		case errors.Is(err, attmodels.ErrInvalidRequestType):
			utils.FailErr(c, http.StatusBadRequest, "Jenis dinas tidak valid", err)
			return
		case errors.Is(err, attmodels.ErrInvalidPICUser):
			utils.FailErr(c, http.StatusBadRequest, "PIC dinas tidak valid", err)
			return
		case errors.Is(err, attmodels.ErrInvalidMemberIDs):
			utils.FailErr(c, http.StatusBadRequest, "Daftar anggota dinas tidak valid", err)
			return
		case errors.Is(err, attmodels.ErrNoActiveContract):
			utils.FailErr(c, http.StatusBadRequest, "Kontrak kerja aktif tidak ditemukan", err)
			return
		case lower == "pengajuan di tanggal tersebut sudah dibuat" ||
			strings.Contains(lower, "pengajuan di tanggal tersebut sudah dibuat"):
			utils.FailErr(c, http.StatusBadRequest, "Pengajuan di tanggal tersebut sudah dibuat", err)
			return
		case lower == "hr_approver_required" || strings.Contains(lower, "hr_approver_required"):
			utils.FailErr(c, http.StatusBadRequest, "Pengajuan dinas dengan uang jalan wajib memiliki approver HR", err)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusCreated, "Pengajuan dinas berhasil dibuat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionCreate,
		nil,
		"",
		"Berhasil membuat pengajuan dinas",
		item,
	)

	go attmodels.GetAttendanceMailer().SendRequestMail(context.Background(), item.ID)
}

// Cancel ...
func (h BusinessTripEmployeeController) Cancel(c *gin.Context) {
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

	var form attpayload.BusinessTripEmployeeCancelForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	if strings.TrimSpace(form.Reason) == "" {
		utils.FailErr(c, http.StatusBadRequest, "Alasan pembatalan wajib diisi", errors.New("reason is empty"))
		return
	}

	item, err := getBusinessTripEmployeeModel().Cancel(c.Request.Context(), reqID, userID, form)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Cancel err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak membatalkan dinas ini", err)
		case "already_final":
			utils.FailErr(c, http.StatusBadRequest, "Dinas sudah tidak dapat dibatalkan", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pengajuan dinas berhasil dibatalkan", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionCancel,
		&reqID,
		"",
		"Berhasil membatalkan pengajuan dinas",
		item,
	)
}

// Approve ...
func (h BusinessTripEmployeeController) Approve(c *gin.Context) {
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

	var form attpayload.BusinessTripApproveForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getBusinessTripEmployeeModel().Approve(c.Request.Context(), reqID, userID, note)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Approve err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak menyetujui dinas ini", err)
		case "already_final":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas sudah final", err)
		case "not_pending":
			utils.FailErr(c, http.StatusBadRequest, "Dinas tidak dalam status menunggu persetujuan", err)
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
		"Berhasil menyetujui pengajuan dinas",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), reqID, userID, "APPROVED", note)
}

// Reject ...
func (h BusinessTripEmployeeController) Reject(c *gin.Context) {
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

	var form attpayload.BusinessTripRejectForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	note := strings.TrimSpace(form.Note)
	if note == "" {
		utils.FailErr(c, http.StatusBadRequest, "Catatan penolakan wajib diisi", errors.New("reject note is empty"))
		return
	}

	item, err := getBusinessTripEmployeeModel().Reject(c.Request.Context(), reqID, userID, note)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.Reject err:", err)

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
		"Berhasil menolak pengajuan dinas",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), reqID, userID, "REJECTED", note)
}

// CreateReimbursement ...
func (h BusinessTripEmployeeController) CreateReimbursement(c *gin.Context) {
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

	var form attpayload.BusinessTripReimbursementCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	items := make([]attpayload.BusinessTripReimbursementItemParam, 0, len(form.Items))
	for _, it := range form.Items {
		label := strings.TrimSpace(it.Label)
		if label == "" {
			continue
		}
		if it.Amount <= 0 {
			utils.FailErr(
				c,
				http.StatusBadRequest,
				"Detail reimbursement wajib diisi dengan nominal yang benar",
				fmt.Errorf("invalid reimbursement amount for label %s", it.Label),
			)
			return
		}
		items = append(items, attpayload.BusinessTripReimbursementItemParam{
			Label:  label,
			Amount: it.Amount,
		})
	}

	if len(items) == 0 {
		if err := c.Request.ParseMultipartForm(32 << 20); err == nil {
			if mf := c.Request.MultipartForm; mf != nil {
				type rawItem struct {
					Label  string
					Amount string
				}
				tmp := map[string]*rawItem{}

				for key, vals := range mf.Value {
					if !strings.HasPrefix(key, "reimbursement_items[") {
						continue
					}
					if len(vals) == 0 {
						continue
					}

					rest := key[len("reimbursement_items["):]
					i := strings.Index(rest, "]")
					if i < 0 || i+2 > len(rest) {
						continue
					}

					indexKey := rest[:i]
					field := strings.TrimPrefix(rest[i+1:], ".")

					item := tmp[indexKey]
					if item == nil {
						item = &rawItem{}
						tmp[indexKey] = item
					}

					switch field {
					case "label":
						item.Label = vals[0]
					case "amount":
						item.Amount = vals[0]
					}
				}

				for _, v := range tmp {
					label := strings.TrimSpace(v.Label)
					if label == "" {
						continue
					}
					amtStr := strings.TrimSpace(v.Amount)
					if amtStr == "" {
						continue
					}
					amt, err := strconv.ParseFloat(amtStr, 64)
					if err != nil || amt <= 0 {
						utils.FailErr(
							c,
							http.StatusBadRequest,
							"Detail reimbursement wajib diisi dengan nominal yang benar",
							fmt.Errorf("invalid reimbursement amount: %v", err),
						)
						return
					}
					items = append(items, attpayload.BusinessTripReimbursementItemParam{
						Label:  label,
						Amount: amt,
					})
				}
			}
		}
	}

	if len(items) == 0 {
		utils.FailErr(c, http.StatusBadRequest, "Detail reimbursement wajib diisi", errors.New("reimbursement_items empty"))
		return
	}

	attachments, err := parseExpenseAttachmentsFromForm(c)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateReimbursement attachments err:", err)
		utils.FailErr(c, http.StatusInternalServerError, "Gagal mengunggah lampiran biaya", err)
		return
	}

	params := attpayload.BusinessTripReimbursementCreateParams{
		RequestID:   reqID,
		ActorID:     userID,
		Note:        strings.TrimSpace(form.Note),
		Items:       items,
		Attachments: attachments,
	}

	item, err := getBusinessTripEmployeeModel().CreateReimbursement(c.Request.Context(), reqID, userID, params)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateReimbursement err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak mengajukan reimbursement untuk dinas ini", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas tidak mengizinkan reimbursement", err)
		case "already_reimbursed":
			utils.FailErr(c, http.StatusBadRequest, "Reimbursement untuk dinas ini sudah pernah diajukan", err)
		case "no_items":
			utils.FailErr(c, http.StatusBadRequest, "Detail reimbursement wajib diisi", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Reimbursement dinas berhasil dibuat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionSubmit,
		&reqID,
		"",
		"Berhasil membuat pengajuan reimbursement dinas",
		item,
	)
}

// CreateRealization ...
func (h BusinessTripEmployeeController) CreateRealization(c *gin.Context) {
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

	var form attpayload.BusinessTripRealizationCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(form.ExpenseAmount), 64)
	if err != nil || amount <= 0 {
		utils.FailErr(c, http.StatusBadRequest, "Nominal biaya tidak valid", err)
		return
	}

	attachments, err := parseExpenseAttachmentsFromForm(c)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateRealization attachments err:", err)
		utils.FailErr(c, http.StatusInternalServerError, "Gagal mengunggah lampiran realisasi", err)
		return
	}

	params := attpayload.BusinessTripRealizationCreateParams{
		RequestID:       reqID,
		ActorID:         userID,
		ExpenseCategory: strings.ToUpper(strings.TrimSpace(form.ExpenseCategory)),
		ExpenseAmount:   amount,
		CurrencyCode:    strings.TrimSpace(form.CurrencyCode),
		PayTo:           strings.TrimSpace(form.PayTo),
		Note:            strings.TrimSpace(form.Note),
		Attachments:     attachments,
	}

	item, err := getBusinessTripEmployeeModel().CreateRealization(c.Request.Context(), reqID, userID, params)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateRealization err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak membuat realisasi untuk dinas ini", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas tidak mengizinkan realisasi", err)
		case "no_cash_advance":
			utils.FailErr(c, http.StatusBadRequest, "Tidak ada uang muka untuk direalisasikan", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Realisasi dinas berhasil dibuat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionSubmit,
		&reqID,
		"",
		"Berhasil membuat realisasi biaya dinas",
		item,
	)
}

// CreateReport ...
func (h BusinessTripEmployeeController) CreateReport(c *gin.Context) {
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

	var form attpayload.BusinessTripReportForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	summary := strings.TrimSpace(form.Summary)
	detail := strings.TrimSpace(form.Detail)

	if summary == "" {
		utils.FailErr(c, http.StatusBadRequest, "Hasil dinas wajib diisi", errors.New("report summary is empty"))
		return
	}

	params := attpayload.BusinessTripReportParams{
		RequestID: reqID,
		ActorID:   userID,
		Summary:   summary,
		Detail:    detail,
	}

	item, err := getBusinessTripEmployeeModel().CreateReport(c.Request.Context(), reqID, userID, params)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateReport err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak mengisi laporan dinas ini", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas tidak mengizinkan laporan hasil dinas", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Laporan hasil dinas berhasil disimpan", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionSubmit,
		&reqID,
		"",
		"Berhasil menyimpan laporan hasil dinas",
		item,
	)
}

// CreateProofs ...
func (h BusinessTripEmployeeController) CreateProofs(c *gin.Context) {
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

	var form attpayload.BusinessTripProofBulkForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid", err)
		return
	}

	items, err := parseProofItemsFromForm(c)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	if len(items) == 0 {
		utils.FailErr(c, http.StatusBadRequest, "Detail bukti dinas wajib diisi", errors.New("proofs empty"))
		return
	}

	params := attpayload.BusinessTripProofParams{
		RequestID: reqID,
		ActorID:   userID,
		Items:     items,
	}

	item, err := getBusinessTripEmployeeModel().CreateProofs(c.Request.Context(), reqID, userID, params)
	if err != nil {
		fmt.Println("BusinessTripEmployeeController.CreateProofs err:", err)

		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda tidak berhak menambahkan bukti dinas ini", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusBadRequest, "Status dinas tidak mengizinkan penambahan bukti dinas", err)
		case "no_items":
			utils.FailErr(c, http.StatusBadRequest, "Detail bukti dinas wajib diisi", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Terjadi kesalahan internal: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Bukti pelaksanaan dinas berhasil disimpan", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"requests",
		utils.ActivityActionSubmit,
		&reqID,
		"",
		"Berhasil menyimpan bukti pelaksanaan dinas",
		item,
	)
}
