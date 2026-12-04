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

// AddressController ...
type AddressController struct{}

// addressModel ...
var addressModel *models.AddressModel

// getAddressModel ...
func getAddressModel() *models.AddressModel {
	if addressModel == nil {
		addressModel = models.NewAddressModel(utils.Cache{R: db.GetRedis()})
	}
	return addressModel
}

// prefix key ...
const (
	addrPrefixDetail = models.AddressPrefixDetail
	addrPrefixList   = models.AddressPrefixList
)

// GetAll ...
func (AddressController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	q := responses.AddressQuery{
		Search:      strings.TrimSpace(c.Query("search")),
		UserID:      userIDPtr,
		AddressType: strings.ToUpper(strings.TrimSpace(c.Query("address_type"))),
		City:        strings.TrimSpace(c.Query("city")),
		Province:    strings.TrimSpace(c.Query("province")),
		PostalCode:  strings.TrimSpace(c.Query("postal_code")),
		Sort:        strings.TrimSpace(c.Query("sort")),
		Order:       strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getAddressModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve addresses", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Addresses retrieved successfully", meta, items)
}

// GetOne ...
func (AddressController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	item, err := getAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve address", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Address retrieved successfully", item)
}

// Create ...
func (AddressController) Create(c *gin.Context) {
	var form payloads.CreateAddressForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	if !MustUserExist(c, form.UserID) {
		return
	}

	form.AddressType = strings.ToUpper(strings.TrimSpace(form.AddressType))

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.addresses",
		form,
		"id",
		map[string]string{
			"address_type": "$%d::sc_user.address_type",
		},
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Address already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create address", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), addrPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Address was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Address created successfully", item)
}

// Update ...
func (AddressController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	oldItem, err := getAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load address before update", err)
		return
	}

	var form payloads.UpdateAddressForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	if form.AddressType != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.AddressType))
		form.AddressType = &v
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.addresses",
		form,
		"id", id,
		map[string]string{
			"address_type": "$%d::sc_user.address_type",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update address", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(addrPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), addrPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	newItem, err := getAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Address was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newItem.UserID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Address updated successfully", newItem)
}

// Delete ...
func (AddressController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	item, err := getAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load address before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.addresses", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete address", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Address not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(addrPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), addrPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Address deleted successfully", item)
}
