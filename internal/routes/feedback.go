package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func FeedbackRoutes(adminStrict *gin.RouterGroup, h *handlers.FeedbackHandler) {
	// Admin dapat melihat daftar kritik & saran anonim untuk pemilihan tertentu
	adminStrict.GET("/elections/:id/feedbacks", h.GetFeedbacksByElection)
	adminStrict.DELETE("/feedback/:id", h.DeleteFeedback)
}
