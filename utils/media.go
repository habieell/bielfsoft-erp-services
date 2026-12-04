package utils

import (
	"mime"
	"net/http"
	"path/filepath"
	"strings"
)

// MultipartReader abstracts multipart file for content sniffing.
type MultipartReader interface {
	Read(p []byte) (n int, err error)
	Seek(offset int64, whence int) (int64, error)
}

// DetectContentTypeFromReader sniffs content-type from stream.
func DetectContentTypeFromReader(r MultipartReader) (string, error) {
	const n = 512
	buf := make([]byte, n)
	read, err := r.Read(buf)
	if err != nil && err.Error() != "EOF" {
		return "", err
	}
	if _, err := r.Seek(0, 0); err != nil {
		return "", err
	}
	return http.DetectContentType(buf[:read]), nil
}

// GuessExtFromContentType maps content-type to preferred extension.
func GuessExtFromContentType(ct string) string {
	switch strings.ToLower(ct) {
	case "image/jpeg", "image/jpg":
		return "jpg"
	case "image/png":
		return "png"
	case "image/webp":
		return "webp"
	case "image/gif":
		return "gif"
	case "application/pdf":
		return "pdf"
	default:
		return "bin"
	}
}

// GuessContentTypeFromFilename maps filename to content-type using extension.
func GuessContentTypeFromFilename(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ext == "" {
		return "application/octet-stream"
	}
	if ct := mime.TypeByExtension("." + ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
