package middlewares

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorLogger ...
func ErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		if c.Writer.Status() < 400 {
			return
		}
		rid := c.GetString("req_id")
		for _, e := range c.Errors {
			log.Printf("level=error time=%s rid=%s method=%s path=%s status=%d err=%q",
				time.Now().UTC().Format(time.RFC3339Nano),
				rid, c.Request.Method, c.FullPath(), c.Writer.Status(), e.Err,
			)
		}
	}
}
