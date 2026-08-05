package middleware

import (
	"net/http"

	"evoting-ika-smauctaf-backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Recovery is a Gin middleware that recovers from panics and returns a
// standardized JSON error response.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				// do not expose internal details
				response.JSONError(c, http.StatusInternalServerError, "internal server error", nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}
