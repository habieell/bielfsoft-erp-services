package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/internal/company/payloads"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

// DepartmentController ...
type DepartmentController struct{}

// departmentModel ...
var departmentModel *models.DepartmentModel

// getDepartmentModel ...
func getDepartmentModel() *models.DepartmentModel {
	if departmentModel == nil {
		departmentModel = models.NewDepartmentModel(utils.Cache{R: db.GetRedis()})
	}
	return departmentModel
}

// prefix key ...
const (
	departmentPrefixDetail = "department"
	departmentPrefixList   = "departments"
)

// GetAll ...
func (DepartmentController) GetAll(c *gin.Context) {
	var officeIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			officeIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
	}

	q := responses.DepartmentQuery{
		Search:   strings.TrimSpace(c.Query("search")),
		OfficeID: officeIDPtr,
		Sort:     strings.TrimSpace(c.Query("sort")),
		Order:    strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getDepartmentModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve departments", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Departments retrieved successfully", meta, items)
}

// GetOne ...
func (DepartmentController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
		return
	}

	item, err := getDepartmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve department", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Department retrieved successfully", item)
}

// Create ...
func (DepartmentController) Create(c *gin.Context) {
	var form payloads.CreateDepartmentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	okOffice, err := getDepartmentModel().OfficeExists(c.Request.Context(), form.OfficeID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
		return
	}
	if !okOffice {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
		return
	}

	conflicts := []string{}
	if form.DirectorID != uuid.Nil && form.ManagerID != uuid.Nil && form.DirectorID == form.ManagerID {
		conflicts = append(conflicts, "director & manager")
	}
	if form.DirectorID != uuid.Nil && form.SupervisorID != uuid.Nil && form.DirectorID == form.SupervisorID {
		conflicts = append(conflicts, "director & supervisor")
	}
	if form.ManagerID != uuid.Nil && form.SupervisorID != uuid.Nil && form.ManagerID == form.SupervisorID {
		conflicts = append(conflicts, "manager & supervisor")
	}
	if len(conflicts) > 0 {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity,
			"One user cannot hold multiple roles in the same department (conflicts: "+strings.Join(conflicts, "; ")+").", nil)
		return
	}

	if form.DirectorID != uuid.Nil {
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), form.DirectorID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate director", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid director_id: user not found", nil)
			return
		}
	}

	if form.ManagerID != uuid.Nil {
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), form.ManagerID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate manager", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid manager_id: user not found", nil)
			return
		}
	}

	if form.SupervisorID != uuid.Nil {
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), form.SupervisorID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate supervisor", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid supervisor_id: user not found", nil)
			return
		}
	}

	id, err := getDepartmentModel().Create(c.Request.Context(), form)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23503" {
			switch pqErr.Constraint {
			case "fk_dept_supervisor_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid supervisor_id: user not found", nil)
				return
			case "fk_dept_manager_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid manager_id: user not found", nil)
				return
			case "fk_dept_director_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid director_id: user not found", nil)
				return
			}
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Department name already exists in this office", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create department", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), departmentPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, form.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	item, err := getDepartmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Department was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Department created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"departments",
		utils.ActivityActionCreate,
		item.ID,
		item.Name,
		"Berhasil menambahkan data departemen",
		item,
	)
}

// Update ...
func (DepartmentController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
		return
	}

	var form payloads.UpdateDepartmentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.OfficeID != nil {
		okOffice, err := getDepartmentModel().OfficeExists(c.Request.Context(), *form.OfficeID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
			return
		}
		if !okOffice {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
			return
		}
	}

	curr, err := getDepartmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve department", err)
		return
	}

	var eDir, eMgr, eSup uuid.UUID
	if curr.DirectorID != nil {
		eDir = *curr.DirectorID
	}
	if curr.ManagerID != nil {
		eMgr = *curr.ManagerID
	}
	if curr.SupervisorID != nil {
		eSup = *curr.SupervisorID
	}

	if form.DirectorID.Set {
		if form.DirectorID.Valid {
			eDir = form.DirectorID.Value
		} else {
			eDir = uuid.Nil
		}
	}
	if form.ManagerID.Set {
		if form.ManagerID.Valid {
			eMgr = form.ManagerID.Value
		} else {
			eMgr = uuid.Nil
		}
	}
	if form.SupervisorID.Set {
		if form.SupervisorID.Valid {
			eSup = form.SupervisorID.Value
		} else {
			eSup = uuid.Nil
		}
	}

	conflicts := []string{}
	if eDir != uuid.Nil && eMgr != uuid.Nil && eDir == eMgr {
		conflicts = append(conflicts, "director & manager")
	}
	if eDir != uuid.Nil && eSup != uuid.Nil && eDir == eSup {
		conflicts = append(conflicts, "director & supervisor")
	}
	if eMgr != uuid.Nil && eSup != uuid.Nil && eMgr == eSup {
		conflicts = append(conflicts, "manager & supervisor")
	}
	if len(conflicts) > 0 {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity,
			"One user cannot hold multiple roles in the same department (conflicts: "+strings.Join(conflicts, "; ")+").", nil)
		return
	}

	if form.DirectorID.Set && form.DirectorID.Valid {
		uid := form.DirectorID.Value
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), uid)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate director", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid director_id: user not found", nil)
			return
		}
	}

	if form.ManagerID.Set && form.ManagerID.Valid {
		uid := form.ManagerID.Value
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), uid)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate manager", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid manager_id: user not found", nil)
			return
		}
	}

	if form.SupervisorID.Set && form.SupervisorID.Valid {
		uid := form.SupervisorID.Value
		exists, err := getDepartmentModel().UserExists(c.Request.Context(), uid)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate supervisor", err)
			return
		}
		if !exists {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid supervisor_id: user not found", nil)
			return
		}
	}

	aff, err := getDepartmentModel().Update(c.Request.Context(), id, form)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23503" {
			switch pqErr.Constraint {
			case "fk_dept_supervisor_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid supervisor_id: user not found", nil)
				return
			case "fk_dept_manager_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid manager_id: user not found", nil)
				return
			case "fk_dept_director_user":
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid director_id: user not found", nil)
				return
			}
		}
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Department name already exists in this office", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update department", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(departmentPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), departmentPrefixList)

	item, err := getDepartmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Department was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, item.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Department updated successfully", item)

	changeDetail := utils.NewChangeDetail(curr, item)

	_ = utils.LogScCompanyActivity(
		c,
		"departments",
		utils.ActivityActionUpdate,
		item.ID,
		item.Name,
		"Mengubah data departemen",
		changeDetail,
	)
}

// Delete ...
func (DepartmentController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
		return
	}

	item, err := getDepartmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load department before deletion", err)
		return
	}

	aff, err := getDepartmentModel().Delete(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete department", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Department not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(departmentPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), departmentPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, item.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Department deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"departments",
		utils.ActivityActionDelete,
		item.ID,
		item.Name,
		"Berhasil menghapus data departemen",
		item,
	)
}
