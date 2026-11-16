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
		allowedOriginsEnv := os.Getenv("CORS_ALLOWED_ORIGINS")
		requestOrigin := c.Request.Header.Get("Origin")

		var isAllowed bool
		var allowedOriginHeader string

		if allowedOriginsEnv == "" || allowedOriginsEnv == "*" {
			isAllowed = true
			if requestOrigin != "" {
				allowedOriginHeader = requestOrigin
			} else {
				allowedOriginHeader = "*"
			}
		} else {
			origins := strings.Split(allowedOriginsEnv, ",")
			for _, o := range origins {
				trimmed := strings.TrimSpace(o)
				if trimmed != "" && (trimmed == "*" || strings.EqualFold(trimmed, requestOrigin)) {
					isAllowed = true
					allowedOriginHeader = requestOrigin
					break
				}
			}
		}

		if isAllowed && allowedOriginHeader != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowedOriginHeader)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Content-Length, Accept, Origin, X-Requested-With, Cache-Control")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Writer.Header().Set("Access-Control-Max-Age", "86400")
			c.Writer.Header().Add("Vary", "Origin")
		}

		// Handle preflight request (OPTIONS)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
