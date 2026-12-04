package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// parseBusinessTripQuery ...
func parseBusinessTripQuery(c *gin.Context) attresp.BusinessTripQuery {
	var q attresp.BusinessTripQuery

	q.Search = strings.TrimSpace(c.Query("search"))
	q.Status = strings.TrimSpace(c.Query("status"))
	q.Sort = strings.TrimSpace(c.Query("sort"))
	q.Order = strings.TrimSpace(c.Query("order"))

	if s := strings.TrimSpace(c.Query("from_date")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.FromDate = &t
		}
	}
	if s := strings.TrimSpace(c.Query("to_date")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.ToDate = &t
		}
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

	return q
}

// parseBusinessTripEmployeeQuery ...
func parseBusinessTripEmployeeQuery(c *gin.Context) attresp.BusinessTripEmployeeQuery {
	var q attresp.BusinessTripEmployeeQuery

	q.Search = strings.TrimSpace(c.Query("search"))
	q.Status = strings.TrimSpace(c.Query("status"))
	q.Sort = strings.TrimSpace(c.Query("sort"))
	q.Order = strings.TrimSpace(c.Query("order"))

	if s := strings.TrimSpace(c.Query("from_date")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.FromDate = &t
		}
	}
	if s := strings.TrimSpace(c.Query("to_date")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.ToDate = &t
		}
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

	return q
}

// parseBusinessTripReimbursementQuery ...
func parseBusinessTripReimbursementQuery(c *gin.Context) attresp.BusinessTripReimbursementQuery {
	var q attresp.BusinessTripReimbursementQuery

	q.Sort = strings.TrimSpace(c.Query("sort"))
	q.Order = strings.TrimSpace(c.Query("order"))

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

	return q
}

// getUserIDOrFail ...
func getUserIDOrFail(c *gin.Context) (uuid.UUID, bool) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", errors.New("missing user id in context"))
		return uuid.Nil, false
	}
	return userID, true
}

// parseRequestAttachmentsFromForm ...
func parseRequestAttachmentsFromForm(c *gin.Context, tripDate time.Time) ([]attresp.BusinessTripAttachment, error) {
	res := make([]attresp.BusinessTripAttachment, 0)

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		return res, nil
	}
	mf := c.Request.MultipartForm
	if mf == nil {
		return res, nil
	}

	files := mf.File["attachments"]
	if len(files) == 0 {
		return res, nil
	}

	dir := "attendances/business-trip/" + tripDate.Format("2006-01-02")

	for _, fh := range files {
		if fh == nil || strings.TrimSpace(fh.Filename) == "" {
			continue
		}

		f, err := fh.Open()
		if err != nil {
			return nil, err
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
			return nil, err
		}
		_ = f.Close()

		res = append(res, attresp.BusinessTripAttachment{
			URL:      key,
			Filename: fh.Filename,
		})
	}

	return res, nil
}

// parseExpenseAttachmentsFromForm ...
func parseExpenseAttachmentsFromForm(c *gin.Context) ([]attpayload.BusinessTripExpenseAttachmentParam, error) {
	res := make([]attpayload.BusinessTripExpenseAttachmentParam, 0)

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		return res, nil
	}
	mf := c.Request.MultipartForm
	if mf == nil {
		return res, nil
	}

	files := mf.File["attachments"]
	if len(files) == 0 {
		return res, nil
	}

	dir := "attendances/business-trip/expenses/" + time.Now().Format("2006-01-02")

	for _, fh := range files {
		if fh == nil || strings.TrimSpace(fh.Filename) == "" {
			continue
		}

		f, err := fh.Open()
		if err != nil {
			return nil, err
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
			return nil, err
		}
		_ = f.Close()

		res = append(res, attpayload.BusinessTripExpenseAttachmentParam{
			URL:      key,
			Filename: fh.Filename,
		})
	}

	return res, nil
}

// parseProofItemsFromForm ...
func parseProofItemsFromForm(c *gin.Context) ([]attpayload.BusinessTripProofItemParam, error) {
	res := make([]attpayload.BusinessTripProofItemParam, 0)

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		return res, nil
	}
	mf := c.Request.MultipartForm
	if mf == nil {
		return res, nil
	}

	type rawProof struct {
		VisitDate string
		Filename  string
	}

	tmp := map[int]*rawProof{}

	for key, vals := range mf.Value {
		if !strings.HasPrefix(key, "proofs[") {
			continue
		}
		if len(vals) == 0 {
			continue
		}

		rest := key[len("proofs["):]
		i := strings.Index(rest, "]")
		if i < 0 || i+2 > len(rest) {
			continue
		}

		idxStr := rest[:i]
		idx, err := strconv.Atoi(idxStr)
		if err != nil {
			continue
		}
		field := strings.TrimPrefix(rest[i+1:], ".")

		item := tmp[idx]
		if item == nil {
			item = &rawProof{}
			tmp[idx] = item
		}

		switch field {
		case "visit_date":
			item.VisitDate = vals[0]
		case "filename":
			item.Filename = vals[0]
		}
	}

	if len(tmp) == 0 {
		return res, nil
	}

	indexes := make([]int, 0, len(tmp))
	for idx := range tmp {
		indexes = append(indexes, idx)
	}
	sort.Ints(indexes)

	for _, idx := range indexes {
		v := tmp[idx]
		visitDateStr := strings.TrimSpace(v.VisitDate)
		filename := strings.TrimSpace(v.Filename)

		if visitDateStr == "" {
			continue
		}

		visitDate, err := time.Parse("2006-01-02", visitDateStr)
		if err != nil {
			return nil, fmt.Errorf("tanggal kunjungan pada bukti ke-%d tidak valid", idx+1)
		}

		fieldKey := fmt.Sprintf("proofs[%d].visit_image", idx)
		fhs := mf.File[fieldKey]
		if len(fhs) == 0 || fhs[0] == nil || strings.TrimSpace(fhs[0].Filename) == "" {
			continue
		}

		fh := fhs[0]

		f, err := fh.Open()
		if err != nil {
			return nil, err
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
		storedFilename := fileID.String() + "." + ext
		dir := "attendances/business-trip/report-evidences/" + visitDate.Format("2006-01-02")
		key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + storedFilename)

		if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
			Bucket:      aws.String(s3config.SpaceName),
			Key:         aws.String(key),
			Body:        f,
			ContentType: aws.String(ct),
			ACL:         s3types.ObjectCannedACLPublicRead,
		}); err != nil {
			_ = f.Close()
			return nil, err
		}
		_ = f.Close()

		displayName := filename
		if displayName == "" {
			displayName = fh.Filename
		}

		res = append(res, attpayload.BusinessTripProofItemParam{
			VisitDate: visitDate,
			URL:       key,
			Filename:  displayName,
		})
	}

	return res, nil
}

// parseDateTime ...
func parseDateTime(date time.Time, clock string) (time.Time, string, error) {
	s := strings.TrimSpace(clock)
	if s == "" {
		return time.Time{}, "", errors.New("time is empty")
	}

	var tt time.Time
	var err error

	layout := "15:04"
	if strings.Count(s, ":") == 2 {
		layout = "15:04:05"
	}

	tt, err = time.Parse(layout, s)
	if err != nil {
		if layout == "15:04:05" {
			tt, err = time.Parse("15:04", s)
		} else {
			tt, err = time.Parse("15:04:05", s)
		}
		if err != nil {
			return time.Time{}, "", err
		}
	}

	h, m, sec := tt.Hour(), tt.Minute(), tt.Second()
	loc := date.Location()
	dt := time.Date(date.Year(), date.Month(), date.Day(), h, m, sec, 0, loc)

	normalized := fmt.Sprintf("%02d:%02d", h, m)
	if strings.Count(s, ":") == 2 || sec != 0 {
		normalized = fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
	}

	return dt, normalized, nil
}
