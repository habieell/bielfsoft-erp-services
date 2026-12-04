package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/models"
	"example.com/jkerp/erp/backend/internal/user/payloads"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// FamilyController ...
type FamilyController struct{}

var familyModel *models.FamilyModel

// getFamilyModel ...
func getFamilyModel() *models.FamilyModel {
	if familyModel == nil {
		familyModel = models.NewFamilyModel(utils.Cache{R: db.GetRedis()})
	}
	return familyModel
}

const (
	familyPrefixDetail = models.FamilyPrefixDetail
	familyPrefixList   = models.FamilyPrefixList
)

// GetAll ...
func (FamilyController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	var depPtr *bool
	if raw := strings.TrimSpace(c.Query("is_dependent")); raw != "" {
		if raw == "true" || raw == "false" {
			v := raw == "true"
			depPtr = &v
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid is_dependent", nil)
			return
		}
	}

	var birthFromPtr *string
	if raw := strings.TrimSpace(c.Query("birth_from")); raw != "" {
		if _, err := utils.ParseDatePtr(&raw); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid birth_from date format (expected YYYY-MM-DD)", nil)
			return
		}
		birthFromPtr = &raw
	}

	var birthToPtr *string
	if raw := strings.TrimSpace(c.Query("birth_to")); raw != "" {
		if _, err := utils.ParseDatePtr(&raw); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid birth_to date format (expected YYYY-MM-DD)", nil)
			return
		}
		birthToPtr = &raw
	}

	rawGender := strings.ToUpper(strings.TrimSpace(c.Query("gender")))
	if rawGender != "" && rawGender != "M" && rawGender != "F" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid gender", nil)
		return
	}

	rawEdu := strings.ToUpper(strings.TrimSpace(c.Query("last_education_level")))
	if rawEdu != "" {
		ok := rawEdu == "PRIMARY" ||
			rawEdu == "LOWER_SECONDARY" ||
			rawEdu == "UPPER_SECONDARY" ||
			rawEdu == "VOCATIONAL" ||
			rawEdu == "DIPLOMA" ||
			rawEdu == "BACHELOR" ||
			rawEdu == "MASTER" ||
			rawEdu == "DOCTORATE" ||
			rawEdu == "OTHER"
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid last_education_level", nil)
			return
		}
	}

	q := responses.FamilyQuery{
		Search:             strings.TrimSpace(c.Query("search")),
		UserID:             userIDPtr,
		Relation:           strings.ToUpper(strings.TrimSpace(c.Query("relation"))),
		IsDependent:        depPtr,
		BirthFrom:          birthFromPtr,
		BirthTo:            birthToPtr,
		Gender:             rawGender,
		LastEducationLevel: rawEdu,
		LastEducationMajor: strings.TrimSpace(c.Query("last_education_major")),
		Occupation:         strings.TrimSpace(c.Query("occupation")),
		Position:           strings.TrimSpace(c.Query("position")),
		Sort:               strings.TrimSpace(c.Query("sort")),
		Order:              strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getFamilyModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve families", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Families retrieved successfully", meta, items)
}

// GetOne ...
func (FamilyController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid family ID", nil)
		return
	}

	item, err := getFamilyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve family", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Family retrieved successfully", item)
}

// Create ...
func (FamilyController) Create(c *gin.Context) {
	var form payloads.CreateFamilyForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	form.Relation = strings.ToUpper(strings.TrimSpace(form.Relation))
	form.Name = strings.TrimSpace(form.Name)

	if form.Gender != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.Gender))
		if v == "" {
			form.Gender = nil
		} else {
			form.Gender = &v
		}
	}
	if form.Phone != nil {
		v := strings.TrimSpace(*form.Phone)
		if v == "" {
			form.Phone = nil
		} else {
			form.Phone = &v
		}
	}
	if form.LastEducationLevel != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.LastEducationLevel))
		if v == "" {
			form.LastEducationLevel = nil
		} else {
			form.LastEducationLevel = &v
		}
	}
	if form.LastEducationMajor != nil {
		v := strings.TrimSpace(*form.LastEducationMajor)
		if v == "" {
			form.LastEducationMajor = nil
		} else {
			form.LastEducationMajor = &v
		}
	}
	if form.Occupation != nil {
		v := strings.TrimSpace(*form.Occupation)
		if v == "" {
			form.Occupation = nil
		} else {
			form.Occupation = &v
		}
	}
	if form.Position != nil {
		v := strings.TrimSpace(*form.Position)
		if v == "" {
			form.Position = nil
		} else {
			form.Position = &v
		}
	}

	if form.Name == "" {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "name is required", nil)
		return
	}

	if form.Phone == nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "phone is required", nil)
		return
	}

	if !MustUserExist(c, form.UserID) {
		return
	}

	if form.Relation == "SPOUSE" {
		if form.MaritalDate == nil || strings.TrimSpace(*form.MaritalDate) == "" {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "marital_date is required for SPOUSE", nil)
			return
		}
		if _, err := utils.ParseDatePtr(form.MaritalDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid marital_date format (expected YYYY-MM-DD)", nil)
			return
		}
	} else {
		if form.BirthDate == nil || strings.TrimSpace(*form.BirthDate) == "" {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "birth_date is required for non-SPOUSE", nil)
			return
		}
		if _, err := utils.ParseDatePtr(form.BirthDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid birth_date format (expected YYYY-MM-DD)", nil)
			return
		}
	}

	if form.BirthDate != nil && strings.TrimSpace(*form.BirthDate) != "" {
		if _, err := utils.ParseDatePtr(form.BirthDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid birth_date format (expected YYYY-MM-DD)", nil)
			return
		}
	}

	if form.MaritalDate != nil && strings.TrimSpace(*form.MaritalDate) != "" {
		if _, err := utils.ParseDatePtr(form.MaritalDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid marital_date format (expected YYYY-MM-DD)", nil)
			return
		}
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.families",
		form,
		"id",
		map[string]string{
			"relation":             "$%d::sc_user.family_relation",
			"birth_date":           "$%d::date",
			"marital_date":         "$%d::date",
			"last_education_level": "$%d::sc_user.education_level",
		},
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create family", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), familyPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getFamilyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Family was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Family created successfully", item)
}

// Update ...
func (FamilyController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid family ID", nil)
		return
	}

	oldItem, err := getFamilyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load family before update", err)
		return
	}

	var form payloads.UpdateFamilyForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.Relation != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.Relation))
		if v == "" {
			form.Relation = nil
		} else {
			form.Relation = &v
		}
	}
	if form.Name != nil {
		v := strings.TrimSpace(*form.Name)
		if v == "" {
			form.Name = nil
		} else {
			form.Name = &v
		}
	}
	if form.Gender != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.Gender))
		if v == "" {
			form.Gender = nil
		} else {
			form.Gender = &v
		}
	}
	if form.Phone != nil {
		v := strings.TrimSpace(*form.Phone)
		if v == "" {
			form.Phone = nil
		} else {
			form.Phone = &v
		}
	}
	if form.LastEducationLevel != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.LastEducationLevel))
		if v == "" {
			form.LastEducationLevel = nil
		} else {
			form.LastEducationLevel = &v
		}
	}
	if form.LastEducationMajor != nil {
		v := strings.TrimSpace(*form.LastEducationMajor)
		if v == "" {
			form.LastEducationMajor = nil
		} else {
			form.LastEducationMajor = &v
		}
	}
	if form.Occupation != nil {
		v := strings.TrimSpace(*form.Occupation)
		if v == "" {
			form.Occupation = nil
		} else {
			form.Occupation = &v
		}
	}
	if form.Position != nil {
		v := strings.TrimSpace(*form.Position)
		if v == "" {
			form.Position = nil
		} else {
			form.Position = &v
		}
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	if form.BirthDate != nil && strings.TrimSpace(*form.BirthDate) != "" {
		if _, err := utils.ParseDatePtr(form.BirthDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid birth_date format (expected YYYY-MM-DD)", nil)
			return
		}
	}

	if form.MaritalDate != nil && strings.TrimSpace(*form.MaritalDate) != "" {
		if _, err := utils.ParseDatePtr(form.MaritalDate); err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid marital_date format (expected YYYY-MM-DD)", nil)
			return
		}
	}

	newRelation := oldItem.Relation
	if form.Relation != nil && strings.TrimSpace(*form.Relation) != "" {
		newRelation = *form.Relation
	}

	if newRelation == "SPOUSE" {
		hasMarital := form.MaritalDate != nil && strings.TrimSpace(*form.MaritalDate) != ""
		if !hasMarital && oldItem.MaritalDate == nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "marital_date is required for SPOUSE", nil)
			return
		}
	} else {
		hasBirth := form.BirthDate != nil && strings.TrimSpace(*form.BirthDate) != ""
		if !hasBirth && oldItem.BirthDate == nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "birth_date is required for non-SPOUSE", nil)
			return
		}
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.families",
		form,
		"id", id,
		map[string]string{
			"relation":             "$%d::sc_user.family_relation",
			"birth_date":           "$%d::date",
			"marital_date":         "$%d::date",
			"last_education_level": "$%d::sc_user.education_level",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update family", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(familyPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), familyPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getFamilyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Family was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Family updated successfully", item)
}

// Delete ...
func (FamilyController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid family ID", nil)
		return
	}

	item, err := getFamilyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load family before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.families", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete family", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Family not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(familyPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), familyPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Family deleted successfully", item)
}
