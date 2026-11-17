package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware menangani konfigurasi Cross-Origin Resource Sharing (CORS)
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedOriginsEnv := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
		requestOrigin := strings.TrimSpace(c.Request.Header.Get("Origin"))

		var allowWildcard bool
		var matchedOrigin string

		if allowedOriginsEnv == "*" {
			allowWildcard = true
		} else if allowedOriginsEnv != "" {
			origins := strings.Split(allowedOriginsEnv, ",")
			for _, o := range origins {
				trimmed := strings.TrimSpace(o)
				if trimmed == "" {
					continue
				}
				if trimmed == "*" {
					allowWildcard = true
					continue
				}
				if requestOrigin != "" && strings.EqualFold(trimmed, requestOrigin) {
					matchedOrigin = requestOrigin
					break
				}
			}
		}

		if matchedOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", matchedOrigin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Content-Length, Accept, Origin, X-Requested-With, Cache-Control")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Writer.Header().Set("Access-Control-Max-Age", "86400")
			c.Writer.Header().Add("Vary", "Origin")
		} else if allowWildcard {
			// Wildcard tidak boleh digabungkan dengan Access-Control-Allow-Credentials: true atau refleksi Origin
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Content-Length, Accept, Origin, X-Requested-With, Cache-Control")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		}

		// Handle preflight request (OPTIONS)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
