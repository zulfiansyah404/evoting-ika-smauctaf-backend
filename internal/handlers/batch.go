package handlers

import (
	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BatchHandler struct {
	DB *gorm.DB
}

func NewBatchHandler(db *gorm.DB) *BatchHandler {
	return &BatchHandler{DB: db}
}

/* Function 1: Get All Batches */
func (h *BatchHandler) GetBatches(c *gin.Context) {
	var batches []models.Batch
	if err := h.DB.Find(&batches).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil batch", nil)
		return
	}
	response.JSONSuccess(c, batches, "")
}

/* Function 2: Add Batch */
func (h *BatchHandler) AddBatch(c *gin.Context) {
	var newBatch models.Batch
	if err := c.ShouldBindJSON(&newBatch); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}
	h.DB.Create(&newBatch)
	response.JSONCreated(c, gin.H{"batch_id": newBatch.ID}, "Batch dibuat")
}

/* Function 3: Update Batch */
func (h *BatchHandler) UpdateBatch(c *gin.Context) {
	id := c.Param("id")
	var batch models.Batch
	if err := h.DB.First(&batch, id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Batch tidak ditemukan", nil)
		return
	}
	
	if err := c.ShouldBindJSON(&batch); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	h.DB.Save(&batch)
	response.JSONSuccess(c, nil, "Batch diperbarui")
}

/* Function 4: Delete Batch */
func (h *BatchHandler) DeleteBatch(c *gin.Context) {
	if err := h.DB.Delete(&models.Batch{}, c.Param("id")).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus batch", nil)
		return
	}
	response.JSONSuccess(c, nil, "Batch dihapus")
}