package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// Approve ...
func (BusinessTripFinanceController) Approve(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("advance_id"))
	advID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID pengajuan dana tidak valid", err)
		return
	}

	var form attpayload.BusinessTripAdvanceApproveForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	var params attpayload.BusinessTripAdvanceApproveParams
	params.Note = strings.TrimSpace(form.Note)

	for _, it := range form.Items {
		itemID, err := uuid.Parse(strings.TrimSpace(it.ItemID))
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "item_id tidak valid", err)
			return
		}
		amt, err := attmodels.ParseFinanceAmount(strings.TrimSpace(it.ApprovedAmount))
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "approved_amount item tidak valid: "+err.Error(), err)
			return
		}
		params.Items = append(params.Items, attpayload.BusinessTripAdvanceApproveItemParam{
			ItemID:         itemID,
			ApprovedAmount: amt,
		})
	}

	item, err := getBusinessTripFinanceModel().FinanceApproveAdvance(c.Request.Context(), advID, userID, params)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "already_final":
			utils.FailErr(c, http.StatusConflict, "Dinas sudah final", err)
		case "forbidden":
			utils.FailErr(c, http.StatusForbidden, "Anda bukan approver finance untuk dinas ini", err)
		case "not_pending":
			utils.FailErr(c, http.StatusBadRequest, "Approval finance tidak dalam status pending", err)
		case "not_ready":
			utils.FailErr(c, http.StatusConflict, "Dinas belum disetujui penuh oleh approver sebelumnya", err)
		case "no_cash_advance":
			utils.FailErr(c, http.StatusBadRequest, "Dinas ini tidak memiliki pengajuan uang jalan", err)
		case "no_advance_items":
			utils.FailErr(c, http.StatusBadRequest, "Item uang jalan tidak ditemukan", err)
		case "invalid_approved_amount":
			utils.FailErr(c, http.StatusBadRequest, "Nilai approved_amount tidak valid", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal menyetujui uang jalan: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Uang jalan berhasil disetujui", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_advances",
		utils.ActivityActionApprove,
		&advID,
		"",
		"Berhasil menyetujui uang jalan dinas",
		item,
	)
}

// PayAdvance ...
func (BusinessTripFinanceController) PayAdvance(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("advance_id"))
	advID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID advance tidak valid", err)
		return
	}

	var form attpayload.BusinessTripFinancePaymentCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	var amount float64
	if s := strings.TrimSpace(form.Amount); s != "" {
		amount, err = attmodels.ParseFinanceAmount(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Jumlah tidak valid: "+err.Error(), err)
			return
		}
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.PaymentDate))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal pembayaran tidak valid: "+err.Error(), err)
		return
	}

	params := attpayload.BusinessTripFinancePaymentCreateParams{
		ActorID:       userID,
		Kind:          "ADVANCE",
		PayTo:         strings.TrimSpace(form.PayTo),
		Amount:        amount,
		CurrencyCode:  strings.TrimSpace(form.CurrencyCode),
		PaymentMethod: strings.TrimSpace(form.PaymentMethod),
		PaymentDate:   payDate,
		PaymentRef:    strings.TrimSpace(form.PaymentRef),
		Note:          strings.TrimSpace(form.Note),
		Attachments:   nil,
		AdvanceID:     &advID,
	}

	if params.PayTo == "" {
		params.PayTo = "EMPLOYEE"
	}
	if params.CurrencyCode == "" {
		params.CurrencyCode = "IDR"
	}

	if s := strings.TrimSpace(form.PayToMemberID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "pay_to_member_id tidak valid", err)
			return
		}
		params.PayToMemberID = &id
	}

	if err := bindFinancePaymentAttachments(c, &params); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Lampiran pembayaran tidak dapat diproses: "+err.Error(), err)
		return
	}

	item, err := getBusinessTripFinanceModel().FinancePayAdvance(c.Request.Context(), advID, userID, params)
	if err != nil {
		switch err.Error() {
		case "no_cash_advance":
			utils.FailErr(c, http.StatusBadRequest, "Dinas ini tidak memiliki pengajuan uang jalan", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusConflict, "Uang jalan belum disetujui atau sudah dibayar", err)
		case "no_approved_amount":
			utils.FailErr(c, http.StatusConflict, "Uang jalan belum memiliki nilai persetujuan", err)
		case "invalid_method":
			utils.FailErr(c, http.StatusBadRequest, "Metode pembayaran tidak valid", err)
		case "amount_mismatch_with_approved":
			utils.FailErr(c, http.StatusBadRequest, "Jumlah pembayaran tidak sama dengan nilai yang disetujui", err)
		case "attachments_required":
			utils.FailErr(c, http.StatusBadRequest, "Bukti pembayaran wajib diunggah", err)
		case "invalid_pay_to_member":
			utils.FailErr(c, http.StatusBadRequest, "Penerima pembayaran tidak valid", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mencatat pembayaran uang jalan: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pembayaran uang jalan berhasil dicatat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_advances",
		utils.ActivityActionSubmit,
		&advID,
		"",
		"Berhasil mencatat pembayaran uang jalan dinas",
		item,
	)
}

// Realization ...
func (BusinessTripFinanceController) Realization(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("advance_id"))
	advID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID advance tidak valid", err)
		return
	}

	var form attpayload.BusinessTripAdvanceRealizationForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	params := attpayload.BusinessTripAdvanceRealizationParams{
		AdvanceID:   advID,
		ActorID:     userID,
		Note:        strings.TrimSpace(form.Note),
		Items:       nil,
		Attachments: nil,
	}

	values := map[string][]string{}
	if c.Request.MultipartForm != nil {
		values = c.Request.MultipartForm.Value
	} else {
		if err := c.Request.ParseForm(); err == nil {
			values = c.Request.PostForm
		}
	}

	type rawItem struct {
		IDStr  string
		AmtStr string
	}
	rawItems := map[string]*rawItem{}

	for key, vals := range values {
		if !strings.HasPrefix(key, "items[") {
			continue
		}

		closeIdx := strings.Index(key, "]")
		if closeIdx <= len("items[") {
			continue
		}

		idx := key[len("items["):closeIdx]

		field := ""
		if len(key) > closeIdx+2 && key[closeIdx+1] == '.' {
			field = key[closeIdx+2:]
		}
		if field == "" {
			continue
		}

		if len(vals) == 0 {
			continue
		}
		v := strings.TrimSpace(vals[0])
		if v == "" {
			continue
		}

		ri, ok := rawItems[idx]
		if !ok {
			ri = &rawItem{}
			rawItems[idx] = ri
		}

		switch field {
		case "advance_item_id":
			ri.IDStr = v
		case "realized_amount":
			ri.AmtStr = v
		}
	}

	for _, ri := range rawItems {
		if strings.TrimSpace(ri.IDStr) == "" && strings.TrimSpace(ri.AmtStr) == "" {
			continue
		}
		if strings.TrimSpace(ri.IDStr) == "" {
			utils.FailErr(c, http.StatusBadRequest, "advance_item_id tidak valid", fmt.Errorf("empty advance_item_id"))
			return
		}

		itemID, err := uuid.Parse(strings.TrimSpace(ri.IDStr))
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "advance_item_id tidak valid", err)
			return
		}

		amt, err := attmodels.ParseFinanceAmount(strings.TrimSpace(ri.AmtStr))
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Nilai realisasi item tidak valid: "+err.Error(), err)
			return
		}

		params.Items = append(params.Items, attpayload.BusinessTripAdvanceRealizationItemParam{
			AdvanceItemID:  itemID,
			RealizedAmount: amt,
		})
	}

	if len(params.Items) == 0 {
		utils.FailErr(c, http.StatusBadRequest, "items wajib diisi", fmt.Errorf("no items"))
		return
	}

	if err := bindAdvanceRealizationAttachments(c, &params); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Lampiran realisasi tidak dapat diproses: "+err.Error(), err)
		return
	}

	item, err := getBusinessTripFinanceModel().FinanceSaveRealization(c.Request.Context(), advID, userID, params)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Advance tidak ditemukan", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusConflict, "Advance belum cair atau sudah dibatalkan", err)
		case "invalid_amount":
			utils.FailErr(c, http.StatusBadRequest, "Nilai realisasi tidak valid", err)
		case "attachments_required":
			utils.FailErr(c, http.StatusBadRequest, "Bukti realisasi wajib diunggah", err)
		case "no_items":
			utils.FailErr(c, http.StatusBadRequest, "Items realisasi tidak valid", err)
		case "no_advance_items":
			utils.FailErr(c, http.StatusBadRequest, "Item advance tidak ditemukan", err)
		case "already_realized":
			utils.FailErr(c, http.StatusConflict, "Advance sudah direalisasi dan diverifikasi", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal menyimpan realisasi advance: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Realisasi advance berhasil disimpan", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_advances",
		utils.ActivityActionSubmit,
		&advID,
		"",
		"Berhasil menyimpan realisasi advance dinas",
		item,
	)
}

// Payment ...
func (BusinessTripFinanceController) Payment(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("id"))
	reqID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID dinas tidak valid", err)
		return
	}

	var form attpayload.BusinessTripFinancePaymentCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	amount, err := attmodels.ParseFinanceAmount(strings.TrimSpace(form.Amount))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Jumlah tidak valid: "+err.Error(), err)
		return
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.PaymentDate))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal pembayaran tidak valid: "+err.Error(), err)
		return
	}

	params := attpayload.BusinessTripFinancePaymentCreateParams{
		RequestID:     reqID,
		ActorID:       userID,
		Kind:          strings.TrimSpace(form.Kind),
		PayTo:         strings.TrimSpace(form.PayTo),
		Amount:        amount,
		CurrencyCode:  strings.TrimSpace(form.CurrencyCode),
		PaymentMethod: strings.TrimSpace(form.PaymentMethod),
		PaymentDate:   payDate,
		PaymentRef:    strings.TrimSpace(form.PaymentRef),
		Note:          strings.TrimSpace(form.Note),
		Attachments:   nil,
	}

	if params.Kind == "" {
		params.Kind = "OTHER"
	}
	if params.PayTo == "" {
		params.PayTo = "EMPLOYEE"
	}
	if params.CurrencyCode == "" {
		params.CurrencyCode = "IDR"
	}

	if s := strings.TrimSpace(form.AdvanceID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "advance_id tidak valid", err)
			return
		}
		params.AdvanceID = &id
	}
	if s := strings.TrimSpace(form.ExpenseID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "expense_id tidak valid", err)
			return
		}
		params.ExpenseID = &id
	}
	if s := strings.TrimSpace(form.PayToMemberID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "pay_to_member_id tidak valid", err)
			return
		}
		params.PayToMemberID = &id
	}

	if err := bindFinancePaymentAttachments(c, &params); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Lampiran pembayaran tidak dapat diproses: "+err.Error(), err)
		return
	}

	item, err := getBusinessTripFinanceModel().FinanceCreatePayment(c.Request.Context(), reqID, userID, params)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Data dinas tidak ditemukan", err)
		case "invalid_amount":
			utils.FailErr(c, http.StatusBadRequest, "Jumlah tidak valid", err)
		case "invalid_method":
			utils.FailErr(c, http.StatusBadRequest, "Metode pembayaran tidak valid", err)
		case "invalid_pay_to_member":
			utils.FailErr(c, http.StatusBadRequest, "Penerima pembayaran tidak valid", err)
		case "reimb_not_found":
			utils.FailErr(c, http.StatusNotFound, "Reimbursement tidak ditemukan", err)
		case "reimb_not_approved":
			utils.FailErr(c, http.StatusConflict, "Reimbursement belum disetujui", err)
		case "reimb_already_paid":
			utils.FailErr(c, http.StatusConflict, "Reimbursement sudah dibayarkan", err)
		case "reimb_invalid_amount":
			utils.FailErr(c, http.StatusBadRequest, "Nilai reimbursement tidak valid", err)
		case "reimb_amount_mismatch":
			utils.FailErr(c, http.StatusBadRequest, "Jumlah pembayaran tidak sama dengan nilai reimbursement", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mencatat pembayaran dinas: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pembayaran dinas berhasil dicatat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_finance_payments",
		utils.ActivityActionSubmit,
		&reqID,
		"",
		"Berhasil mencatat pembayaran dinas",
		item,
	)
}

// ApproveReimbursement ...
func (BusinessTripFinanceController) ApproveReimbursement(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("id"))
	reimbID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID reimbursement tidak valid", err)
		return
	}

	var form attpayload.BusinessTripReimbursementApproveForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	params := attpayload.BusinessTripReimbursementApproveParams{
		Note:  strings.TrimSpace(form.Note),
		Items: make([]attpayload.BusinessTripReimbursementApproveItemParam, 0),
	}

	for _, it := range form.Items {
		expenseIDStr := strings.TrimSpace(it.ExpenseID)
		approvedStr := strings.TrimSpace(it.ApprovedAmount)

		if expenseIDStr == "" && approvedStr == "" {
			continue
		}
		if expenseIDStr == "" {
			utils.FailErr(c, http.StatusBadRequest, "expense_id tidak valid", fmt.Errorf("empty expense_id"))
			return
		}
		if approvedStr == "" {
			utils.FailErr(c, http.StatusBadRequest, "approved_amount item tidak valid", fmt.Errorf("empty approved_amount"))
			return
		}

		expID, err := uuid.Parse(expenseIDStr)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "expense_id tidak valid", err)
			return
		}

		amt, err := attmodels.ParseFinanceAmount(approvedStr)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "approved_amount item tidak valid: "+err.Error(), err)
			return
		}

		params.Items = append(params.Items, attpayload.BusinessTripReimbursementApproveItemParam{
			ExpenseID:      expID,
			ApprovedAmount: amt,
		})
	}

	if len(params.Items) == 0 {
		utils.FailErr(c, http.StatusBadRequest, "items wajib diisi", fmt.Errorf("no items"))
		return
	}

	item, err := getBusinessTripFinanceModel().FinanceApproveReimbursement(
		c.Request.Context(),
		reimbID,
		userID,
		params,
	)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Reimbursement tidak ditemukan", err)
		case "no_items":
			utils.FailErr(c, http.StatusBadRequest, "Items reimburs tidak valid", err)
		case "invalid_amount":
			utils.FailErr(c, http.StatusBadRequest, "Nilai approved_amount tidak valid", err)
		case "invalid_expense":
			utils.FailErr(c, http.StatusBadRequest, "Item reimbursement tidak valid", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusBadRequest, "Status reimbursement tidak valid untuk disetujui", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal menyetujui reimbursement: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Reimbursement berhasil disetujui", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_expenses",
		utils.ActivityActionApprove,
		&reimbID,
		"",
		"Berhasil menyetujui reimbursement dinas",
		item,
	)
}

// PayRealization ...
func (BusinessTripFinanceController) PayRealization(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", fmt.Errorf("missing user context"))
		return
	}

	raw := strings.TrimSpace(c.Param("advance_id"))
	advID, err := uuid.Parse(raw)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "ID advance tidak valid", err)
		return
	}

	var form attpayload.BusinessTripFinancePaymentCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body permintaan tidak valid: "+err.Error(), err)
		return
	}

	var amount float64
	if s := strings.TrimSpace(form.Amount); s != "" {
		amount, err = attmodels.ParseFinanceAmount(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "Jumlah tidak valid: "+err.Error(), err)
			return
		}
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.PaymentDate))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Tanggal pembayaran tidak valid: "+err.Error(), err)
		return
	}

	params := attpayload.BusinessTripFinancePaymentCreateParams{
		ActorID:       userID,
		Kind:          "REALIZATION",
		PayTo:         strings.TrimSpace(form.PayTo),
		Amount:        amount,
		CurrencyCode:  strings.TrimSpace(form.CurrencyCode),
		PaymentMethod: strings.TrimSpace(form.PaymentMethod),
		PaymentDate:   payDate,
		PaymentRef:    strings.TrimSpace(form.PaymentRef),
		Note:          strings.TrimSpace(form.Note),
		Attachments:   nil,
	}

	if s := strings.TrimSpace(form.PayToMemberID); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "pay_to_member_id tidak valid", err)
			return
		}
		params.PayToMemberID = &id
	}

	if err := bindFinancePaymentAttachments(c, &params); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Lampiran pembayaran tidak dapat diproses: "+err.Error(), err)
		return
	}

	item, err := getBusinessTripFinanceModel().FinancePayRealization(c.Request.Context(), advID, userID, params)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.FailErr(c, http.StatusNotFound, "Advance tidak ditemukan", err)
		case "invalid_status":
			utils.FailErr(c, http.StatusConflict, "Advance belum cair atau sudah diselesaikan", err)
		case "realization_not_verified":
			utils.FailErr(c, http.StatusConflict, "Realisasi advance belum diverifikasi", err)
		case "no_difference":
			utils.FailErr(c, http.StatusConflict, "Tidak ada selisih realisasi yang perlu dibayar", err)
		case "amount_mismatch_with_difference":
			utils.FailErr(c, http.StatusBadRequest, "Jumlah pembayaran tidak sama dengan selisih realisasi", err)
		case "invalid_amount":
			utils.FailErr(c, http.StatusBadRequest, "Jumlah tidak valid", err)
		case "invalid_method":
			utils.FailErr(c, http.StatusBadRequest, "Metode pembayaran tidak valid", err)
		case "invalid_pay_to_member":
			utils.FailErr(c, http.StatusBadRequest, "Penerima pembayaran tidak valid", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, fmt.Sprintf("Gagal mencatat pembayaran realisasi advance: %v", err), err)
		}
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Pembayaran selisih realisasi advance berhasil dicatat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryBusinessTrip,
		"business_trip_advances",
		utils.ActivityActionSubmit,
		&advID,
		"",
		"Berhasil mencatat pembayaran selisih realisasi advance dinas",
		item,
	)
}

// bindFinancePaymentAttachments ...
func bindFinancePaymentAttachments(c *gin.Context, params *attpayload.BusinessTripFinancePaymentCreateParams) error {
	mf := c.Request.MultipartForm
	if mf == nil || len(mf.File) == 0 {
		return nil
	}

	files := mf.File["attachments"]
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			return err
		}

		ct, sniffErr := utils.DetectContentTypeFromReader(f)
		if sniffErr != nil || ct == "application/octet-stream" {
			ct = utils.GuessContentTypeFromFilename(fh.Filename)
		}
		ext := utils.GuessExtFromContentType(ct)
		if ext == "" {
			ext = strings.TrimPrefix(strings.ToLower(filepath.Ext(fh.Filename)), ".")
		}

		fileID := uuid.New()
		dir := "attendances/business-trip/finance-payments/" + time.Now().Format("2006-01-02")
		filename := fileID.String() + "." + ext
		key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

		if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
			Bucket:      aws.String(s3config.SpaceName),
			Key:         aws.String(key),
			Body:        f,
			ContentType: aws.String(ct),
			ACL:         s3types.ObjectCannedACLPublicRead,
		}); err != nil {
			_ = f.Close()
			return err
		}
		_ = f.Close()

		params.Attachments = append(params.Attachments, attpayload.BusinessTripFinancePaymentAttachmentParam{
			URL:      key,
			Filename: fh.Filename,
		})
	}

	return nil
}

// bindAdvanceRealizationAttachments ...
func bindAdvanceRealizationAttachments(c *gin.Context, params *attpayload.BusinessTripAdvanceRealizationParams) error {
	mf := c.Request.MultipartForm
	if mf == nil || len(mf.File) == 0 {
		return nil
	}

	files := mf.File["attachments"]
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			return err
		}

		ct, sniffErr := utils.DetectContentTypeFromReader(f)
		if sniffErr != nil || ct == "application/octet-stream" {
			ct = utils.GuessContentTypeFromFilename(fh.Filename)
		}
		ext := utils.GuessExtFromContentType(ct)
		if ext == "" {
			ext = strings.TrimPrefix(strings.ToLower(filepath.Ext(fh.Filename)), ".")
		}

		fileID := uuid.New()
		dir := "attendances/business-trip/advance-realizations/" + time.Now().Format("2006-01-02")
		filename := fileID.String() + "." + ext
		key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

		if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
			Bucket:      aws.String(s3config.SpaceName),
			Key:         aws.String(key),
			Body:        f,
			ContentType: aws.String(ct),
			ACL:         s3types.ObjectCannedACLPublicRead,
		}); err != nil {
			_ = f.Close()
			return err
		}
		_ = f.Close()

		params.Attachments = append(params.Attachments, attpayload.BusinessTripFinancePaymentAttachmentParam{
			URL:      key,
			Filename: fh.Filename,
		})
	}

	return nil
}
