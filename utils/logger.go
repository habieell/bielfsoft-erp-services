package utils

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

var logCloser io.Closer

// InitFileLogger ...
func InitFileLogger() {
	path := Env("LOG_FILE", "logs/error.log")
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		logCloser = f
		log.SetOutput(io.MultiWriter(os.Stdout, f))
	}
	log.SetFlags(0)
}

// CloseFileLogger ...
func CloseFileLogger() {
	if logCloser != nil {
		_ = logCloser.Close()
	}
}

// FailErr ...
func FailErr(c *gin.Context, code int, msg string, err error) {
	if err != nil {
		_ = c.Error(err)
	}
	Fail(c, code, msg)
}
