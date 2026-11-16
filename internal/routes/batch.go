package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	
	"github.com/gin-gonic/gin"
)

// BatchRoutes mendaftarkan rute publik dan admin untuk entitas Batch
func BatchRoutes(public *gin.RouterGroup, adminReadable *gin.RouterGroup, adminStrict *gin.RouterGroup, h *handlers.BatchHandler) {
	// Rute Read (Admin & Operator)
	adminReadable.GET("/batches", h.GetBatches)

	// Rute Mutasi (Khusus Admin)
	adminStrict.POST("/batch", h.AddBatch)
	adminStrict.POST("/batches", h.AddMultipleBatches)
	adminStrict.PUT("/batch/:id", h.UpdateBatch)
	adminStrict.DELETE("/batch/:id", h.DeleteBatch)
	adminStrict.POST("/batches/bulk-delete", h.BulkDeleteBatches)
}