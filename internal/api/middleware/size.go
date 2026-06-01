package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// LimitUploadSize returns a middleware that rejects requests whose body exceeds
// maxBytes. Pass cfg.MaxUploadMB<<20 as the limit so the value comes from config.
func LimitUploadSize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("file too large: maximum upload size is %d MB", maxBytes>>20),
			})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
