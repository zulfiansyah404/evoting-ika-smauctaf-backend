package handlers

import "github.com/gin-gonic/gin"

func getActorContext(c *gin.Context) (userID *string, role string) {
	if val, ok := c.Get("user_id"); ok {
		if idStr, ok := val.(string); ok && idStr != "" {
			userID = &idStr
		}
	}
	if val, ok := c.Get("role"); ok {
		if roleStr, ok := val.(string); ok {
			role = roleStr
		}
	}
	return
}
