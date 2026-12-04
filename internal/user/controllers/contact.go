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

// ContactController ...
type ContactController struct{}

// contactModel ...
var contactModel *models.ContactModel

// getContactModel ...
func getContactModel() *models.ContactModel {
	if contactModel == nil {
		contactModel = models.NewContactModel(utils.Cache{R: db.GetRedis()})
	}
	return contactModel
}

// prefix key ...
const (
	contactPrefixDetail = models.ContactPrefixDetail
	contactPrefixList   = models.ContactPrefixList
)

// GetAll ...
func (ContactController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	q := responses.ContactQuery{
		Search: strings.TrimSpace(c.Query("search")),
		UserID: userIDPtr,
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

	items, meta, err := getContactModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contacts", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Contacts retrieved successfully", meta, items)
}

// GetOne ...
func (ContactController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contact ID", nil)
		return
	}

	item, err := getContactModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contact", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contact retrieved successfully", item)
}

// Create ...
func (ContactController) Create(c *gin.Context) {
	var form payloads.CreateContactForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustUserExist(c, form.UserID) {
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.contacts",
		form,
		"id",
		nil,
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Contact already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create contact", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), contactPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getContactModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contact was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contact created successfully", item)
}

// Update ...
func (ContactController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contact ID", nil)
		return
	}

	oldItem, err := getContactModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load contact before update", err)
		return
	}

	var form payloads.UpdateContactForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.contacts",
		form,
		"id", id,
		nil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Contact already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update contact", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(contactPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), contactPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getContactModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contact was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Contact updated successfully", item)
}

// Delete ...
func (ContactController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contact ID", nil)
		return
	}

	item, err := getContactModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load contact before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.contacts", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete contact", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contact not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(contactPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), contactPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Contact deleted successfully", item)
}
