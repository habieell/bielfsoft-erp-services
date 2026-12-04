package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/models"
	"example.com/jkerp/erp/backend/internal/user/payloads"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// UserController ...
type UserController struct{}

// userModel ...
var userModel *models.UserModel

// getUserModel ...
func getUserModel() *models.UserModel {
	if userModel == nil {
		userModel = models.NewUserModel(utils.Cache{R: db.GetRedis()})
	}
	return userModel
}

// GetAll ...
func (UserController) GetAll(c *gin.Context) {
	var companyIDPtr, officeIDPtr, departmentIDPtr, positionIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			companyIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			officeIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("department_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			departmentIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("position_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			positionIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
			return
		}
	}

	gender := strings.ToUpper(strings.TrimSpace(c.Query("gender")))
	bloodType := strings.ToUpper(strings.TrimSpace(c.Query("blood_type")))
	maritalStatus := strings.ToUpper(strings.TrimSpace(c.Query("marital_status")))

	q := responses.UserQuery{
		Search:        strings.TrimSpace(c.Query("search")),
		CompanyID:     companyIDPtr,
		OfficeID:      officeIDPtr,
		DepartmentID:  departmentIDPtr,
		PositionID:    positionIDPtr,
		Gender:        gender,
		BloodType:     bloodType,
		MaritalStatus: maritalStatus,
		Sort:          strings.TrimSpace(c.Query("sort")),
		Order:         strings.TrimSpace(c.Query("order")),
	}

	rawPage := strings.TrimSpace(c.Query("page"))
	rawPerPage := strings.TrimSpace(c.Query("per_page"))

	p, errP := strconv.Atoi(rawPage)
	pp, errPP := strconv.Atoi(rawPerPage)

	if rawPage == "" || rawPerPage == "" || errP != nil || errPP != nil || p <= 0 || pp <= 0 {
		q.Page = 0
		q.PerPage = 0
	} else {
		q.Page = p
		q.PerPage = pp
	}

	items, meta, err := getUserModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve users", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Users retrieved successfully", meta, items)
}

// GetAllByEmployee ...
func (UserController) GetAllByEmployee(c *gin.Context) {
	var companyIDPtr, officeIDPtr, departmentIDPtr, positionIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			companyIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			officeIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("department_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			departmentIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("position_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			positionIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
			return
		}
	}

	gender := strings.ToUpper(strings.TrimSpace(c.Query("gender")))
	bloodType := strings.ToUpper(strings.TrimSpace(c.Query("blood_type")))
	maritalStatus := strings.ToUpper(strings.TrimSpace(c.Query("marital_status")))

	q := responses.UserQuery{
		Search:        strings.TrimSpace(c.Query("search")),
		CompanyID:     companyIDPtr,
		OfficeID:      officeIDPtr,
		DepartmentID:  departmentIDPtr,
		PositionID:    positionIDPtr,
		Gender:        gender,
		BloodType:     bloodType,
		MaritalStatus: maritalStatus,
		Sort:          strings.TrimSpace(c.Query("sort")),
		Order:         strings.TrimSpace(c.Query("order")),
	}

	rawPage := strings.TrimSpace(c.Query("page"))
	rawPerPage := strings.TrimSpace(c.Query("per_page"))

	p, errP := strconv.Atoi(rawPage)
	pp, errPP := strconv.Atoi(rawPerPage)

	if rawPage == "" || rawPerPage == "" || errP != nil || errPP != nil || p <= 0 || pp <= 0 {
		q.Page = 0
		q.PerPage = 0
	} else {
		q.Page = p
		q.PerPage = pp
	}

	items, meta, err := getUserModel().GetAllByEmployee(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve users", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Users retrieved successfully", meta, items)
}

// GetOne ...
func (UserController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	item, err := getUserModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve user", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "User retrieved successfully", item)
}

// Me ...
func (UserController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getUserModel().GetOne(c.Request.Context(), userID)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve user", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "User retrieved successfully", item)
}

// UpdateMe ...
func (UserController) UpdateMe(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	var form payloads.UpdateUserForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	aff, err := getUserModel().Update(c.Request.Context(), userID, form)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "NIP or Email already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update user", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, userID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getUserModel().GetOne(c.Request.Context(), userID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "User was updated, but failed to reload the record", err)
		return
	}

	_ = cache.SetJSON(c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.ID), item, utils.WithJitter(120*time.Second, 20))

	msg := "User updated successfully"
	if aff == 0 {
		msg = "User updated successfully (no changes applied)"
	}

	utils.StandarizedResponse(c, false, http.StatusOK, msg, item)
}

// Create ...
func (UserController) Create(c *gin.Context) {
	var form payloads.CreateUserForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	id, err := getUserModel().Create(c.Request.Context(), form)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "NIP or Email already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create user", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getUserModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "User was created, but failed to reload the record", err)
		return
	}

	_ = cache.SetJSON(c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.ID), item, utils.WithJitter(120*time.Second, 20))

	utils.StandarizedResponse(c, false, http.StatusOK, "User created successfully", item)
}

// Update ...
func (UserController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	var form payloads.UpdateUserForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	aff, err := getUserModel().Update(c.Request.Context(), id, form)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "NIP or Email already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update user", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getUserModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "User was updated, but failed to reload the record", err)
		return
	}

	_ = cache.SetJSON(c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.ID), item, utils.WithJitter(120*time.Second, 20))

	msg := "User updated successfully"
	if aff == 0 {
		msg = "User updated successfully (no changes applied)"
	}

	utils.StandarizedResponse(c, false, http.StatusOK, msg, item)
}

// Delete ...
func (UserController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	aff, err := getUserModel().Delete(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete user", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "User not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "User deleted successfully", nil)
}
