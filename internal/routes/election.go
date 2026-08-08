package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// ElectionRoutes mendaftarkan rute publik dan admin untuk entitas Election
func ElectionRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.ElectionHandler) {
	// Rute Publik
	public.GET("/elections", h.GetElections)
	
	// Rute Admin
	admin.POST("/elections", h.AddElection)
	admin.PUT("/elections/:id", h.UpdateElection)
	admin.DELETE("/elections/:id", h.DeleteElection)
}
