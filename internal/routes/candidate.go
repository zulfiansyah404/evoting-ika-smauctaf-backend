package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// CandidateRoutes mendaftarkan rute publik dan admin untuk entitas Candidate
func CandidateRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.CandidateHandler) {
	// Rute Admin
	public.GET("/candidates", h.GetCandidates)
	admin.POST("/candidates", h.AddCandidate)
	admin.PUT("/candidates/:id", h.UpdateCandidate)
	admin.DELETE("/candidates/:id", h.DeleteCandidate)
	admin.POST("/candidates/bulk-delete", h.BulkDeleteCandidates)
}