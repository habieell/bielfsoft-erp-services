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

// EducationController ...
type EducationController struct{}

var educationModel *models.EducationModel

// getEducationModel ...
func getEducationModel() *models.EducationModel {
	if educationModel == nil {
		educationModel = models.NewEducationModel(utils.Cache{R: db.GetRedis()})
	}
	return educationModel
}

const (
	eduPrefixDetail = models.EducationPrefixDetail
	eduPrefixList   = models.EducationPrefixList
)

// GetAll ...
func (EducationController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	q := responses.EducationQuery{
		Search: strings.TrimSpace(c.Query("search")),
		UserID: userIDPtr,
		Level:  strings.ToUpper(strings.TrimSpace(c.Query("level"))),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getEducationModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve educations", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Educations retrieved successfully", meta, items)
}

// GetOne ...
func (EducationController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid education ID", nil)
		return
	}

	item, err := getEducationModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve education", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Education retrieved successfully", item)
}

// Create ...
func (EducationController) Create(c *gin.Context) {
	var form payloads.CreateEducationForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	form.Level = strings.ToUpper(strings.TrimSpace(form.Level))
	form.Institution = strings.TrimSpace(form.Institution)

	if form.Institution == "" {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "institution is required", nil)
		return
	}

	if !MustUserExist(c, form.UserID) {
		return
	}

	var entryTime, gradTime *time.Time

	if form.EntryYear != nil {
		t, err := utils.ParseDatePtr(form.EntryYear)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid entry_year format (expected YYYY-MM-DD)", nil)
			return
		}
		entryTime = t
	}

	if form.GraduationYear != nil {
		t, err := utils.ParseDatePtr(form.GraduationYear)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid graduation_year format (expected YYYY-MM-DD)", nil)
			return
		}
		gradTime = t
	}

	if entryTime != nil && gradTime != nil && entryTime.After(*gradTime) {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "entry_year must be <= graduation_year", nil)
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.educations",
		form,
		"id",
		map[string]string{
			"level":           "$%d::sc_user.education_level",
			"entry_year":      "$%d::date",
			"graduation_year": "$%d::date",
		},
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create education", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), eduPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getEducationModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Education was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Education created successfully", item)
}

// Update ...
func (EducationController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid education ID", nil)
		return
	}

	oldItem, err := getEducationModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load education before update", err)
		return
	}

	var form payloads.UpdateEducationForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.Level != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.Level))
		form.Level = &v
	}

	if form.Institution != nil {
		v := strings.TrimSpace(*form.Institution)
		form.Institution = &v
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	var entryTime, gradTime *time.Time

	if form.EntryYear != nil {
		t, err := utils.ParseDatePtr(form.EntryYear)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid entry_year format (expected YYYY-MM-DD)", nil)
			return
		}
		entryTime = t
	}

	if form.GraduationYear != nil {
		t, err := utils.ParseDatePtr(form.GraduationYear)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid graduation_year format (expected YYYY-MM-DD)", nil)
			return
		}
		gradTime = t
	}

	if entryTime != nil && gradTime != nil && entryTime.After(*gradTime) {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "entry_year must be <= graduation_year", nil)
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.educations",
		form,
		"id", id,
		map[string]string{
			"level":           "$%d::sc_user.education_level",
			"entry_year":      "$%d::date",
			"graduation_year": "$%d::date",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update education", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(eduPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), eduPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	newItem, err := getEducationModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Education was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newItem.UserID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Education updated successfully", newItem)
}

// Delete ...
func (EducationController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid education ID", nil)
		return
	}

	item, err := getEducationModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load education before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.educations", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete education", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Education not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(eduPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), eduPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Education deleted successfully", item)
}
