package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const panelPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; " +
	"connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// BrowserRules tells the browser to refuse foreign scripts, and to never show our pages inside another site.
func BrowserRules() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		if strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			c.Header("Strict-Transport-Security", "max-age=15552000")
		}
		if strings.HasPrefix(c.Request.URL.Path, "/_admin") {
			c.Header("Content-Security-Policy", panelPolicy)
		}
		c.Next()
	}
}
