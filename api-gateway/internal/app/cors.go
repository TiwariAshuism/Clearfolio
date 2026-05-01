package app

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// corsFromEnv enables browser calls from admin SPA origins when
// ADMIN_CORS_ORIGINS is set (comma-separated full origins, e.g.
// http://localhost:3000). Empty disables CORS headers.
func corsFromEnv() gin.HandlerFunc {
	raw := os.Getenv("ADMIN_CORS_ORIGINS")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	var origins []string
	for _, p := range strings.Split(raw, ",") {
		if o := strings.TrimSpace(p); o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		reqOrigin := c.Request.Header.Get("Origin")
		allowed := false
		for _, o := range origins {
			if o == "*" || o == reqOrigin {
				allowed = true
				break
			}
		}
		if allowed && reqOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", reqOrigin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set(
				"Access-Control-Allow-Headers",
				"Authorization, Content-Type, X-Act-As-User",
			)
			c.Writer.Header().Set(
				"Access-Control-Allow-Methods",
				"GET, POST, PUT, PATCH, DELETE, OPTIONS",
			)
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
