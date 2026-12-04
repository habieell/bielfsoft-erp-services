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

// DocumentController ...
type DocumentController struct{}

// documentModel ...
var documentModel *models.DocumentModel

// getDocumentModel ...
func getDocumentModel() *models.DocumentModel {
	if documentModel == nil {
		documentModel = models.NewDocumentModel(utils.Cache{R: db.GetRedis()})
	}
	return documentModel
}

// prefix key ...
const (
	docPrefixDetail = models.DocumentPrefixDetail
	docPrefixList   = models.DocumentPrefixList
)

// GetAll ...
func (DocumentController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	q := responses.DocumentQuery{
		Search:       strings.TrimSpace(c.Query("search")),
		UserID:       userIDPtr,
		DocumentType: strings.ToUpper(strings.TrimSpace(c.Query("document_type"))),
		Sort:         strings.TrimSpace(c.Query("sort")),
		Order:        strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getDocumentModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve documents", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Documents retrieved successfully", meta, items)
}

// GetOne ...
func (DocumentController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid document ID", nil)
		return
	}
	item, err := getDocumentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve document", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Document retrieved successfully", item)
}

// Create ...
func (DocumentController) Create(c *gin.Context) {
	var form payloads.CreateDocumentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	form.DocumentType = strings.ToUpper(strings.TrimSpace(form.DocumentType))

	if !MustUserExist(c, form.UserID) {
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.documents",
		form,
		"id",
		map[string]string{
			"document_type": "$%d::sc_user.document_type",
		},
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Document already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create document", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), docPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getDocumentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Document was created, but failed to reload the record", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Document created successfully", item)
}

// Update ...
func (DocumentController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid document ID", nil)
		return
	}

	oldItem, err := getDocumentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load document before update", err)
		return
	}

	var form payloads.UpdateDocumentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	if form.DocumentType != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.DocumentType))
		form.DocumentType = &v
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.documents",
		form,
		"id", id,
		map[string]string{
			"document_type": "$%d::sc_user.document_type",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Document already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update document", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(docPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), docPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getDocumentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Document was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Document updated successfully", item)
}

// Delete ...
func (DocumentController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid document ID", nil)
		return
	}

	item, err := getDocumentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load document before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.documents", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete document", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Document not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(docPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), docPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Document deleted successfully", item)
}
