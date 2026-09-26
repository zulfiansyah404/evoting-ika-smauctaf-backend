package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetActorContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Context with user_id and role", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		expectedID := "b3df4a32-1e94-4d87-9bb3-5f28c2e64b71"
		expectedRole := "admin"

		c.Set("user_id", expectedID)
		c.Set("role", expectedRole)

		userID, role := getActorContext(c)
		if userID == nil || *userID != expectedID {
			t.Errorf("expected userID %s, got %v", expectedID, userID)
		}
		if role != expectedRole {
			t.Errorf("expected role %s, got %s", expectedRole, role)
		}
	})

	t.Run("Context without user_id and role", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		userID, role := getActorContext(c)
		if userID != nil {
			t.Errorf("expected nil userID, got %v", userID)
		}
		if role != "" {
			t.Errorf("expected empty role, got %s", role)
		}
	})
}
