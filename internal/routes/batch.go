package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	
	"github.com/gin-gonic/gin"
)

// BatchRoutes mendaftarkan rute publik dan admin untuk entitas Batch
func BatchRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.BatchHandler) {
	// Rute Admin
	public.GET("/batches", h.GetBatches)
	admin.POST("/batches", h.AddBatch)
	admin.PUT("/batches/:id", h.UpdateBatch)
	admin.DELETE("/batches/:id", h.DeleteBatch)
}