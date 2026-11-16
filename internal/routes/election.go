package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// ElectionRoutes mendaftarkan rute publik dan admin untuk entitas Election
func ElectionRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.ElectionHandler) {
	// Rute Publik (hanya status active dan complete)
	public.GET("/elections", h.GetElections)

	// Rute Admin (semua status termasuk inactive)
	admin.GET("/elections", h.GetAdminElections)
	admin.POST("/elections", h.AddElection)
	admin.PUT("/elections/:id", h.UpdateElection)
	admin.PUT("/elections/:id/complete", h.CompleteElection)
	admin.DELETE("/elections/:id", h.DeleteElection)
	admin.POST("/elections/bulk-delete", h.BulkDeleteElections)
}
