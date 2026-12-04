package controllers

import (
	"database/sql"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetmodels "example.com/jkerp/erp/backend/internal/assets/models"
	assetpayload "example.com/jkerp/erp/backend/internal/assets/payloads"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// AssetFileController ...
type AssetFileController struct{}

var assetFileModel *assetmodels.AssetFileModel

// getAssetFileModel ...
func getAssetFileModel() *assetmodels.AssetFileModel {
	if assetFileModel == nil {
		assetFileModel = assetmodels.NewAssetFileModel(utils.Cache{R: db.GetRedis()})
	}
	return assetFileModel
}

const (
	assetFilePrefixDetailKey = "asset_file"
	assetFilePrefixListKey   = "asset_files"
)

// GetAll ...
func (AssetFileController) GetAll(c *gin.Context) {
	var assetIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("asset_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset ID", nil)
			return
		}
		assetIDPtr = &id
	}

	q := assetresp.AssetFileQuery{
		Search:   strings.TrimSpace(c.Query("search")),
		AssetID:  assetIDPtr,
		FileType: strings.TrimSpace(c.Query("file_type")),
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

	items, meta, err := getAssetFileModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset files", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Asset files retrieved successfully", meta, items)
}

// GetOne ...
func (AssetFileController) GetOne(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset file ID", nil)
		return
	}

	item, err := getAssetFileModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset file not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset file", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset file retrieved successfully", item)
}

// Create ...
func (AssetFileController) Create(c *gin.Context) {
	var form assetpayload.CreateAssetFileForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	assetID, err := uuid.Parse(strings.TrimSpace(form.AssetID))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset_id", nil)
		return
	}

	ok, err := assetmodels.AssetExists(c.Request.Context(), assetID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate asset", err)
		return
	}
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid asset_id", nil)
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "File is required", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("asset file close error: %v", cerr)
		}
	}()

	ct, sniffErr := utils.DetectContentTypeFromReader(file)
	if sniffErr != nil || ct == "application/octet-stream" {
		ct = utils.GuessContentTypeFromFilename(header.Filename)
	}
	ext := utils.GuessExtFromContentType(ct)

	filename := uuid.New().String()
	if ext != "" {
		filename += "." + ext
	}

	dir := "assets/files/" + assetID.String()
	key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

	if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPublicRead,
	}); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "File could not be uploaded", err)
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_assets.asset_files",
		struct {
			AssetID     uuid.UUID `json:"asset_id"`
			FileType    string    `json:"file_type"`
			FileName    string    `json:"file_name"`
			FileURL     string    `json:"file_url"`
			Description string    `json:"description"`
		}{
			AssetID:     assetID,
			FileType:    strings.ToUpper(strings.TrimSpace(form.FileType)),
			FileName:    header.Filename,
			FileURL:     key,
			Description: strings.TrimSpace(form.Description),
		},
		"id",
		nil,
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create asset file", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetFilePrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetFilePrefixListKey)

	item, err := getAssetFileModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset file was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset file created successfully", item)
}

// Update ...
func (AssetFileController) Update(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset file ID", nil)
		return
	}

	oldItem, err := getAssetFileModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset file not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load asset file before update", err)
		return
	}

	var form assetpayload.UpdateAssetFileForm
	if err := c.ShouldBind(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	newAssetID := oldItem.AssetID
	if strings.TrimSpace(form.AssetID) != "" {
		parsedAssetID, err := uuid.Parse(strings.TrimSpace(form.AssetID))
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset_id", nil)
			return
		}
		ok, err := assetmodels.AssetExists(c.Request.Context(), parsedAssetID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate asset", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid asset_id", nil)
			return
		}
		newAssetID = parsedAssetID
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "File is required", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("asset file close error: %v", cerr)
		}
	}()

	ct, sniffErr := utils.DetectContentTypeFromReader(file)
	if sniffErr != nil || ct == "application/octet-stream" {
		ct = utils.GuessContentTypeFromFilename(header.Filename)
	}
	ext := utils.GuessExtFromContentType(ct)

	filename := uuid.New().String()
	if ext != "" {
		filename += "." + ext
	}

	dir := "assets/files/" + newAssetID.String()
	key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

	if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPublicRead,
	}); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "File could not be uploaded", err)
		return
	}

	fileType := oldItem.FileType
	if strings.TrimSpace(form.FileType) != "" {
		fileType = strings.ToUpper(strings.TrimSpace(form.FileType))
	}

	description := ""
	if oldItem.Description != nil {
		description = strings.TrimSpace(*oldItem.Description)
	}
	if strings.TrimSpace(form.Description) != "" {
		description = strings.TrimSpace(form.Description)
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_assets.asset_files",
		struct {
			AssetID     *uuid.UUID `json:"asset_id"`
			FileType    *string    `json:"file_type"`
			FileName    *string    `json:"file_name"`
			FileURL     *string    `json:"file_url"`
			Description *string    `json:"description"`
		}{
			AssetID:     &newAssetID,
			FileType:    &fileType,
			FileName:    &header.Filename,
			FileURL:     &key,
			Description: &description,
		},
		"id",
		id,
		nil,
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update asset file", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset file not found", nil)
		return
	}

	if oldItem.FileURL != "" {
		_, _ = s3config.S3Client.DeleteObject(c.Request.Context(), &s3.DeleteObjectInput{
			Bucket: aws.String(s3config.SpaceName),
			Key:    aws.String(oldItem.FileURL),
		})
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetFilePrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetFilePrefixListKey)

	item, err := getAssetFileModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset file was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset file updated successfully", item)
}

// Delete ...
func (AssetFileController) Delete(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset file ID", nil)
		return
	}

	item, err := getAssetFileModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset file not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load asset file before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_assets.asset_files", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete asset file", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset file not found", nil)
		return
	}

	if item.FileURL != "" {
		_, _ = s3config.S3Client.DeleteObject(c.Request.Context(), &s3.DeleteObjectInput{
			Bucket: aws.String(s3config.SpaceName),
			Key:    aws.String(item.FileURL),
		})
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetFilePrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetFilePrefixListKey)

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset file deleted successfully", item)
}
