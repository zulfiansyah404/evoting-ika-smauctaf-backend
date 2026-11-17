package handlers

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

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

	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	allStr := c.Query("all")

	// If no pagination params or all=true, return all (backward-compatible for dropdowns)
	if allStr == "true" || (pageStr == "" && limitStr == "") {
		if err := query.Order("number ASC").Find(&batches).Error; err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil batch", nil)
			return
		}
		response.JSONSuccess(c, batches, "")
		return
	}

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	limit := 10
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	if err := query.Count(&total).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghitung total data batch", nil)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	if err := query.Order("number ASC").Limit(limit).Offset(offset).Find(&batches).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil batch", nil)
		return
	}

	response.JSONPaginated(c, batches, response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, "")
}

/* Function 2: Add Batch */
func (h *BatchHandler) AddBatch(c *gin.Context) {
	var newBatch models.Batch
	if err := c.ShouldBindJSON(&newBatch); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	newBatch.Name = strings.TrimSpace(newBatch.Name)

	// Cek isi dari branch, hanya boleh "Deli Serdang" atau "Sukoharjo"
	if !isValidBranch(newBatch.Branch) {
		response.JSONError(c, http.StatusBadRequest, "Branch hanya boleh diisi 'Deli Serdang' atau 'Sukoharjo'", nil)
		return
	}

	// Cek apakah batch dengan nama yang sama sudah ada (case-insensitive)
	var existingBatch models.Batch
	if err := h.DB.Where("LOWER(name) = LOWER(?)", newBatch.Name).First(&existingBatch).Error; err == nil {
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
		newBatch.Name = strings.TrimSpace(newBatch.Name)

		// Cek isi dari branch, hanya boleh "Deli Serdang" atau "Sukoharjo"
		if !isValidBranch(newBatch.Branch) {
			response.JSONError(c, http.StatusBadRequest, "Branch hanya boleh diisi 'Deli Serdang' atau 'Sukoharjo'", nil)
			return
		}

		// Cek apakah batch dengan nama yang sama sudah ada (case-insensitive)
		var existingBatch models.Batch
		if err := h.DB.Where("LOWER(name) = LOWER(?)", newBatch.Name).First(&existingBatch).Error; err == nil {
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

	batch.Name = strings.TrimSpace(batch.Name)
	if !isValidBranch(batch.Branch) {
		response.JSONError(c, http.StatusBadRequest, "Branch hanya boleh diisi 'Deli Serdang' atau 'Sukoharjo'", nil)
		return
	}

	// Cek apakah ada batch lain dengan nama yang sama (case-insensitive)
	var existingBatch models.Batch
	if err := h.DB.Where("LOWER(name) = LOWER(?) AND id <> ?", batch.Name, id).First(&existingBatch).Error; err == nil {
		response.JSONError(c, http.StatusConflict, "Batch dengan nama yang sama sudah ada", nil)
		return
	}

	if err := h.DB.Save(&batch).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
			response.JSONError(c, http.StatusConflict, "Batch dengan nama yang sama sudah ada", nil)
			return
		}
		response.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui batch", nil)
		return
	}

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

/* Function 5: Bulk Delete Batches */
func (h *BatchHandler) BulkDeleteBatches(c *gin.Context) {
	var input BulkDeleteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: daftar ID diperlukan", nil)
		return
	}

	var validIDs []string
	for _, id := range input.IDs {
		trimmed := strings.TrimSpace(id)
		if trimmed != "" {
			validIDs = append(validIDs, trimmed)
		}
	}

	if len(validIDs) == 0 {
		response.JSONError(c, http.StatusBadRequest, "Tidak ada ID angkatan yang valid", nil)
		return
	}

	res := h.DB.Delete(&models.Batch{}, "id IN ?", validIDs)
	if res.Error != nil {
		if strings.Contains(res.Error.Error(), "foreign key") || strings.Contains(res.Error.Error(), "violates foreign key constraint") {
			response.JSONError(c, http.StatusConflict, "Beberapa angkatan tidak dapat dihapus karena masih memiliki pengguna/alumni yang terdaftar", nil)
			return
		}
		log.Printf("[ERROR] Gagal menghapus batch angkatan di database: %v", res.Error)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat menghapus data angkatan", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "batch",
		Details:   fmt.Sprintf("Menghapus %d angkatan sekaligus", res.RowsAffected),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, gin.H{"deleted_count": res.RowsAffected}, fmt.Sprintf("%d angkatan berhasil dihapus", res.RowsAffected))
}
