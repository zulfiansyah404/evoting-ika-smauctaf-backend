package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func QuestionRoutes(public *gin.RouterGroup, adminStrict *gin.RouterGroup, h *handlers.QuestionHandler) {
	// Publik / Voter dapat melihat pertanyaan suatu pemilihan
	public.GET("/elections/:id/questions", h.GetQuestionsByElection)

	// Admin dapat mengelola pertanyaan
	adminStrict.GET("/questions/:id", h.GetAdminQuestionsByElection)
	adminStrict.POST("/question", h.AddQuestion)
	adminStrict.PUT("/question/:id", h.UpdateQuestion)
	adminStrict.DELETE("/question/:id", h.DeleteQuestion)
}
