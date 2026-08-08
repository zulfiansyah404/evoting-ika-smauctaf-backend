package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	
	"github.com/gin-gonic/gin"
)

// BatchRoutes mendaftarkan rute publik dan admin untuk entitas Batch
func BatchRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.BatchHandler) {
	// Rute Admin
	admin.GET("/batches", h.GetBatches)
	admin.POST("/batch", h.AddBatch)
	admin.POST("/batches", h.AddMultipleBatches)
	admin.PUT("/batch/:id", h.UpdateBatch)
	admin.DELETE("/batch/:id", h.DeleteBatch)
}