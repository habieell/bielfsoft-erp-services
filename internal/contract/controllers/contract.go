package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	contractmodels "example.com/jkerp/erp/backend/internal/contract/models"
	"example.com/jkerp/erp/backend/internal/contract/payloads"
	"example.com/jkerp/erp/backend/internal/contract/responses"
	"example.com/jkerp/erp/backend/utils"
)

// ContractController ...
type ContractController struct{}

// contractModel ...
var contractModel *contractmodels.ContractModel

// getContractModel ...
func getContractModel() *contractmodels.ContractModel {
	if contractModel == nil {
		contractModel = contractmodels.NewContractModel(utils.Cache{R: db.GetRedis()})
	}
	return contractModel
}

const (
	contractPrefixDetail = "contract"
	contractPrefixList   = "contracts"
)

func eqUUIDPtr(a, b *uuid.UUID) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func eqIntPtr(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// GetAll ...
func (ContractController) GetAll(c *gin.Context) {
	var userIDPtr, compIDPtr, offIDPtr, deptIDPtr, posIDPtr, wsIDPtr *uuid.UUID
	var hasAnnualLeavePtr *bool

	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
		userIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
		compIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
		offIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("department_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
			return
		}
		deptIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("position_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
			return
		}
		posIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("work_schedules_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule ID", nil)
			return
		}
		wsIDPtr = &id
	}
	if raw := strings.TrimSpace(c.Query("has_annual_leave")); raw != "" {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid has_annual_leave value", nil)
			return
		}
		hasAnnualLeavePtr = &val
	}

	q := responses.ContractQuery{
		Search:         strings.TrimSpace(c.Query("search")),
		UserID:         userIDPtr,
		CompanyID:      compIDPtr,
		OfficeID:       offIDPtr,
		DepartmentID:   deptIDPtr,
		PositionID:     posIDPtr,
		WorkScheduleID: wsIDPtr,
		Status:         strings.TrimSpace(c.Query("status")),
		AttendanceMode: strings.TrimSpace(c.Query("attendance_mode")),
		HasAnnualLeave: hasAnnualLeavePtr,
		Sort:           strings.TrimSpace(c.Query("sort")),
		Order:          strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getContractModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contracts", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Contracts retrieved successfully", meta, items)
}

// GetAllByMe ...
func (ContractController) GetAllByMe(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	var hasAnnualLeavePtr *bool
	if raw := strings.TrimSpace(c.Query("has_annual_leave")); raw != "" {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid has_annual_leave value", nil)
			return
		}
		hasAnnualLeavePtr = &val
	}

	q := responses.ContractQuery{
		Search:         strings.TrimSpace(c.Query("search")),
		UserID:         &userID,
		CompanyID:      nil,
		OfficeID:       nil,
		DepartmentID:   nil,
		PositionID:     nil,
		WorkScheduleID: nil,
		Status:         strings.TrimSpace(c.Query("status")),
		AttendanceMode: strings.TrimSpace(c.Query("attendance_mode")),
		HasAnnualLeave: hasAnnualLeavePtr,
		Sort:           strings.TrimSpace(c.Query("sort")),
		Order:          strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getContractModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contracts for current user", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "My contracts retrieved successfully", meta, items)
}

// GetOne ...
func (ContractController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
		return
	}

	item, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contract", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract retrieved successfully", item)
}

// GetOneByMe ...
func (ContractController) GetOneByMe(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
		return
	}

	item, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contract", err)
		return
	}

	if item.UserID != userID {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "My contract retrieved successfully", item)
}

// Create ...
func (ContractController) Create(c *gin.Context) {
	var form payloads.CreateContractForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !ctMustUserExist(c, form.UserID) {
		return
	}
	if !ctMustCompanyExist(c, form.CompanyID) {
		return
	}
	if !ctMustOfficeExist(c, form.OfficeID) {
		return
	}
	if !ctMustDepartmentIfProvided(c, form.DepartmentID) {
		return
	}
	if !ctMustPositionIfProvided(c, form.PositionID) {
		return
	}

	if !ctValidateAttendanceRules(c, form.AttendanceMode, form.WorkScheduleID, form.TargetWorkMinutes) {
		return
	}

	mode := strings.ToUpper(strings.TrimSpace(form.AttendanceMode))
	if mode == "SCHEDULED" {
		if !ctMustWorkScheduleIfProvided(c, form.WorkScheduleID) {
			return
		}
		form.TargetWorkMinutes = nil
	}
	if mode == "FLEXIBLE" {
		form.WorkScheduleID = nil
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_contract.contracts",
		form,
		"id",
		map[string]string{
			"start_date": "$%d::date",
			"end_date":   "$%d::date",
			"status":     "$%d::sc_contract.contract_status",
		},
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create contract", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractPrefixList)

	item, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contract was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract created successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contracts",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data kontrak karyawan",
		item,
		&item.CompanyID,
	)
}

// Update ...
func (ContractController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
		return
	}

	current, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load contract before update", err)
		return
	}

	var form payloads.UpdateContractForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.UserID != nil && !ctMustUserExist(c, *form.UserID) {
		return
	}
	if form.CompanyID != nil && !ctMustCompanyExist(c, *form.CompanyID) {
		return
	}
	if form.OfficeID != nil && !ctMustOfficeExist(c, *form.OfficeID) {
		return
	}
	if !ctMustDepartmentIfProvided(c, form.DepartmentID) {
		return
	}
	if !ctMustPositionIfProvided(c, form.PositionID) {
		return
	}
	if !ctMustWorkScheduleIfProvided(c, form.WorkScheduleID) {
		return
	}

	finalMode := strings.ToUpper(strings.TrimSpace(current.AttendanceMode))
	if form.AttendanceMode != nil {
		finalMode = strings.ToUpper(strings.TrimSpace(*form.AttendanceMode))
	}

	finalWS := current.WorkScheduleID
	if form.WorkScheduleID != nil {
		finalWS = form.WorkScheduleID
	}

	finalTarget := current.TargetWorkMinutes
	if form.TargetWorkMinutes != nil {
		finalTarget = form.TargetWorkMinutes
	}

	if finalMode == "SCHEDULED" {
		finalTarget = nil
	}
	if finalMode == "FLEXIBLE" {
		finalWS = nil
	}

	if !ctValidateAttendanceRules(c, finalMode, finalWS, finalTarget) {
		return
	}

	needUpdate := form.UserID != nil ||
		form.CompanyID != nil ||
		form.OfficeID != nil ||
		form.DepartmentID != nil ||
		form.PositionID != nil ||
		form.HasAnnualLeave != nil ||
		form.StartDate != nil ||
		form.EndDate != nil ||
		form.Status != nil ||
		form.BankName != nil ||
		form.BankAccountNo != nil ||
		form.AttendanceMode != nil ||
		form.WorkScheduleID != nil ||
		form.TargetWorkMinutes != nil

	if !needUpdate {
		modeSame := strings.ToUpper(strings.TrimSpace(current.AttendanceMode)) == finalMode
		wsSame := eqUUIDPtr(current.WorkScheduleID, finalWS)
		targetSame := eqIntPtr(current.TargetWorkMinutes, finalTarget)
		if modeSame && wsSame && targetSame {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found or no fields to update", nil)
			return
		}
	}

	sets := []string{}
	args := []interface{}{}
	add := func(expr string, val interface{}) {
		sets = append(sets, expr)
		args = append(args, val)
	}

	modeSame := strings.ToUpper(strings.TrimSpace(current.AttendanceMode)) == finalMode
	wsSame := eqUUIDPtr(current.WorkScheduleID, finalWS)
	targetSame := eqIntPtr(current.TargetWorkMinutes, finalTarget)

	if !modeSame || !wsSame || !targetSame {
		add("attendance_mode = $"+strconv.Itoa(len(args)+1), finalMode)
		add("work_schedules_id = $"+strconv.Itoa(len(args)+1), finalWS)
		add("target_work_minutes = $"+strconv.Itoa(len(args)+1), finalTarget)
	}

	if form.UserID != nil {
		add("user_id = $"+strconv.Itoa(len(args)+1), *form.UserID)
	}
	if form.CompanyID != nil {
		add("company_id = $"+strconv.Itoa(len(args)+1), *form.CompanyID)
	}
	if form.OfficeID != nil {
		add("office_id = $"+strconv.Itoa(len(args)+1), *form.OfficeID)
	}
	if form.DepartmentID != nil {
		add("department_id = $"+strconv.Itoa(len(args)+1), *form.DepartmentID)
	}
	if form.PositionID != nil {
		add("position_id = $"+strconv.Itoa(len(args)+1), *form.PositionID)
	}
	if form.HasAnnualLeave != nil {
		add("has_annual_leave = $"+strconv.Itoa(len(args)+1), *form.HasAnnualLeave)
	}
	if form.StartDate != nil {
		add("start_date = $"+strconv.Itoa(len(args)+1)+"::date", *form.StartDate)
	}
	if form.EndDate != nil {
		add("end_date = $"+strconv.Itoa(len(args)+1)+"::date", *form.EndDate)
	}
	if form.Status != nil {
		add("status = $"+strconv.Itoa(len(args)+1)+"::sc_contract.contract_status", strings.ToUpper(strings.TrimSpace(*form.Status)))
	}
	if form.BankName != nil {
		add("bank_name = $"+strconv.Itoa(len(args)+1), *form.BankName)
	}
	if form.BankAccountNo != nil {
		add("bank_account_no = $"+strconv.Itoa(len(args)+1), *form.BankAccountNo)
	}

	if len(sets) == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found or no fields to update", nil)
		return
	}

	args = append(args, id)
	sqlUpdate := "UPDATE sc_contract.contracts SET " + strings.Join(sets, ", ") + " WHERE id = $" + strconv.Itoa(len(args))

	res, err := db.GetDB().Db.ExecContext(c.Request.Context(), sqlUpdate, args...)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update contract", err)
		return
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(contractPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractPrefixList)

	item, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contract was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract updated successfully", item)

	changeDetail := utils.NewChangeDetail(current, item)

	_ = utils.LogScContractActivity(
		c,
		"contracts",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data kontrak karyawan",
		changeDetail,
		&item.CompanyID,
	)
}

// Delete ...
func (ContractController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
		return
	}

	item, err := getContractModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load contract before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_contract.contracts", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete contract", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(contractPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract deleted successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contracts",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data kontrak karyawan",
		item,
		&item.CompanyID,
	)
}
