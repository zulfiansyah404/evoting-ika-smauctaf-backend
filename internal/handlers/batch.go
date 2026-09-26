package handlers

import (
	"fmt"
	"net/http"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BatchHandler struct {
	DB    *gorm.DB
	Audit *services.AuditService
}

// Fungsi untuk validasi apakah batch antara "Deli Serdang" dan "Sukoharjo"
func isValidBranch(branch string) bool {
	return branch == "Deli Serdang" || branch == "Sukoharjo"
}

func NewBatchHandler(db *gorm.DB) *BatchHandler {
	return &BatchHandler{
		DB:    db,
		Audit: services.NewAuditService(db),
	}
}

/* Function 1: Get All Batches */
func (h *BatchHandler) GetBatches(c *gin.Context) {
	var batches []models.Batch
	query := h.DB.Model(&models.Batch{})

	if branch := c.Query("branch"); branch != "" {
		query = query.Where("branch ILIKE ?", "%"+branch+"%")
	}

	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("name ILIKE ? OR CAST(number AS TEXT) ILIKE ? OR branch ILIKE ?", term, term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("name ILIKE ? OR CAST(number AS TEXT) ILIKE ? OR branch ILIKE ?", term, term, term)
	}

	if err := query.Order("number ASC").Find(&batches).Error; err != nil {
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

	// Cek isi dari branch, hanya boleh "Deli Serdang" atau "Sukoharjo"
	if !isValidBranch(newBatch.Branch) {
		response.JSONError(c, http.StatusBadRequest, "Branch hanya boleh diisi 'Deli Serdang' atau 'Sukoharjo'", nil)
		return
	}

	// Cek apakah batch dengan nama yang sama sudah ada
	var existingBatch models.Batch
	if err := h.DB.Where("name = ?", newBatch.Name).First(&existingBatch).Error; err == nil {
		response.JSONError(c, http.StatusConflict, "Batch dengan nama yang sama sudah ada", nil)
		return
	}

	// Cek apakah batch dengan nomor dan branch yang sama sudah ada
	var existingBatchByNumberAndBranch models.Batch
	if err := h.DB.Where("number = ? AND branch = ?", newBatch.Number, newBatch.Branch).First(&existingBatchByNumberAndBranch).Error; err == nil {
		response.JSONError(c, http.StatusConflict, "Batch dengan nomor dan branch yang sama sudah ada", nil)
		return
	}

	if err := h.DB.Create(&newBatch).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat batch", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "batch",
		EntityID:  newBatch.ID,
		Details:   fmt.Sprintf("Membuat angkatan baru: %s (%s, ke-%d)", newBatch.Name, newBatch.Branch, newBatch.Number),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, gin.H{"batch_id": newBatch.ID}, "Batch dibuat")
}

/* Function 2.5: Add Multiple Batches */
func (h *BatchHandler) AddMultipleBatches(c *gin.Context) {
	var newBatches []models.Batch
	if err := c.ShouldBindJSON(&newBatches); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	for _, newBatch := range newBatches {
		// Cek isi dari branch, hanya boleh "Deli Serdang" atau "Sukoharjo"
		if !isValidBranch(newBatch.Branch) {
			response.JSONError(c, http.StatusBadRequest, "Branch hanya boleh diisi 'Deli Serdang' atau 'Sukoharjo'", nil)
			return
		}

		// Cek apakah batch dengan nama yang sama sudah ada
		var existingBatch models.Batch
		if err := h.DB.Where("name = ?", newBatch.Name).First(&existingBatch).Error; err == nil {
			response.JSONError(c, http.StatusConflict, "Batch dengan nama yang sama sudah ada", nil)
			return
		}

		if err := h.DB.Create(&newBatch).Error; err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal membuat batch", nil)
			return
		}
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "batch",
		Details:   fmt.Sprintf("Membuat %d angkatan secara massal", len(newBatches)),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, nil, "Batches dibuat")
}

/* Function 3: Update Batch */
func (h *BatchHandler) UpdateBatch(c *gin.Context) {
	id := c.Param("id")
	var batch models.Batch
	if err := h.DB.First(&batch, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Batch tidak ditemukan", nil)
		return
	}

	if err := c.ShouldBindJSON(&batch); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	h.DB.Save(&batch)

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "batch",
		EntityID:  batch.ID,
		Details:   fmt.Sprintf("Memperbarui data angkatan: %s (%s, ke-%d)", batch.Name, batch.Branch, batch.Number),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Batch diperbarui")
}

/* Function 4: Delete Batch */
func (h *BatchHandler) DeleteBatch(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&models.Batch{}, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus batch", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "batch",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus angkatan dengan ID: %s", id),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Batch dihapus")
}
