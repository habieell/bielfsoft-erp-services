package controllers

import (
	"log"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// BucketController ...
type BucketController struct{}

// multipartFile ...
type multipartFile interface {
	Read(p []byte) (n int, err error)
	Seek(offset int64, whence int) (int64, error)
}

// normalizeDir ...
func normalizeDir(dir string) string {
	dir = strings.TrimSpace(dir)
	dir = strings.TrimPrefix(dir, "/")
	dir = strings.TrimSuffix(dir, "/")
	if dir == "" {
		return ""
	}
	parts := strings.FieldsFunc(dir, func(r rune) bool { return r == '/' })
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return strings.Join(parts, "/")
}

// detectContentType ...
func detectContentType(file multipartFile) (string, error) {
	const sniffLen = 512
	buf := make([]byte, sniffLen)
	n, err := file.Read(buf)
	if err != nil && err.Error() != "EOF" {
		return "", err
	}
	if _, err := file.Seek(0, 0); err != nil {
		return "", err
	}
	return http.DetectContentType(buf[:n]), nil
}

func pickExt(origFilename, contentType string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(origFilename), "."))
	if ext == "" {
		if es, _ := mime.ExtensionsByType(contentType); len(es) > 0 {
			ext = strings.TrimPrefix(es[0], ".")
		}
	}
	if ext == "" {
		switch contentType {
		case "image/jpeg", "image/jpg":
			ext = "jpg"
		case "image/png":
			ext = "png"
		case "image/webp":
			ext = "webp"
		case "image/gif":
			ext = "gif"
		case "application/pdf":
			ext = "pdf"
		default:
			ext = "bin"
		}
	}
	return ext
}

func buildKey(base, visibility, directory, filename string) string {
	base = strings.TrimSuffix(base, "/")
	visibility = strings.Trim(visibility, "/")
	directory = normalizeDir(directory)

	if directory == "" {
		return path.Clean(base + "/" + visibility + "/" + filename)
	}
	return path.Clean(base + "/" + visibility + "/" + directory + "/" + filename)
}

// UploadPublic ...
func (BucketController) UploadPublic(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "File could not be read", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("bucket: close file error: %v", cerr)
		}
	}()

	dirRaw := c.PostForm("directory")
	dir := normalizeDir(dirRaw)

	ct, err := detectContentType(file)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusInternalServerError, "Failed to inspect file", nil)
		return
	}

	ext := pickExt(header.Filename, ct)
	filename := uuid.New().String() + "." + ext
	key := buildKey("jkerp-erp", "public", dir, filename)

	_, err = s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "File could not be uploaded", err)
		return
	}

	host := strings.TrimPrefix(s3config.Endpoint, "https://")
	publicURL := "https://" + s3config.SpaceName + "." + host + "/" + key

	utils.StandarizedResponse(c, false, http.StatusOK, "File created", gin.H{
		"key":          key,
		"filename":     filename,
		"directory":    dir,
		"content_type": ct,
		"size":         header.Size,
		"visibility":   "public",
		"url":          publicURL,
	})
}

// UploadPrivate ...
func (BucketController) UploadPrivate(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "File could not be read", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("bucket: close file error: %v", cerr)
		}
	}()

	dirRaw := c.PostForm("directory")
	dir := normalizeDir(dirRaw)

	ct, err := detectContentType(file)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusInternalServerError, "Failed to inspect file", nil)
		return
	}

	ext := pickExt(header.Filename, ct)
	filename := uuid.New().String() + "." + ext
	key := buildKey("jkerp-erp", "private", dir, filename)

	_, err = s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPrivate,
	})
	if err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "File could not be uploaded", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "File created", gin.H{
		"key":          key,
		"filename":     filename,
		"directory":    dir,
		"content_type": ct,
		"size":         header.Size,
		"visibility":   "private",
	})
}

// PresignPrivate ...
func (BucketController) PresignPrivate(c *gin.Context) {
	key := strings.TrimSpace(c.Query("key"))
	if key == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing key", nil)
		return
	}

	expStr := strings.TrimSpace(c.DefaultQuery("expires", "300"))
	sec, _ := strconv.Atoi(expStr)
	if sec <= 0 {
		sec = 300
	}

	var contentType string
	var contentLength int64
	if head, err := s3config.S3Client.HeadObject(c, &s3.HeadObjectInput{
		Bucket: aws.String(s3config.SpaceName),
		Key:    aws.String(key),
	}); err == nil {
		if head.ContentType != nil {
			contentType = *head.ContentType
		}
		if head.ContentLength != nil {
			contentLength = *head.ContentLength
		}
	}

	ps := s3.NewPresignClient(s3config.S3Client)
	out, err := ps.PresignGetObject(
		c,
		&s3.GetObjectInput{
			Bucket: aws.String(s3config.SpaceName),
			Key:    aws.String(key),
		},
		s3.WithPresignExpires(time.Duration(sec)*time.Second),
	)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusInternalServerError, "Failed to sign request", nil)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Presigned URL generated", gin.H{
		"key":            key,
		"url":            out.URL,
		"expires_in":     sec,
		"content_type":   contentType,
		"content_length": contentLength,
	})
}

// DeleteObject ...
func (BucketController) DeleteObject(c *gin.Context) {
	raw := c.Param("key")
	key := strings.TrimSpace(strings.TrimPrefix(raw, "/"))
	if key == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing key", nil)
		return
	}

	_, err := s3config.S3Client.DeleteObject(c, &s3.DeleteObjectInput{
		Bucket: aws.String(s3config.SpaceName),
		Key:    aws.String(key),
	})
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Failed to delete file", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "File deleted successfully", gin.H{
		"key": "/" + key,
	})
}
