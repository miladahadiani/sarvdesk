package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxBody = 4 << 20

// BodyLimit keeps a stranger from filling the memory with one huge message.
// Uploads of apps and backups have their own, larger limits.
func BodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if p := c.Request.URL.Path; c.Request.Body != nil && p != "/api/admin/apps" && !strings.HasPrefix(p, "/api/admin/backup/") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		}
		c.Next()
	}
}
