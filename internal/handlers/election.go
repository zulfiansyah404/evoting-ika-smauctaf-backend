package handlers

import (
	"fmt"
	"net/http"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ElectionHandler struct {
	DB    *gorm.DB
	Audit *services.AuditService
}

func NewElectionHandler(db *gorm.DB) *ElectionHandler {
	return &ElectionHandler{
		DB:    db,
		Audit: services.NewAuditService(db),
	}
}

type ElectionInput struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time" binding:"required"`
	EndTime     time.Time `json:"end_time" binding:"required"`
	Status      string    `json:"status"`
}

/* Function 1: Get Public Elections (hanya active dan complete) */
func (h *ElectionHandler) GetElections(c *gin.Context) {
	var elections []models.Election
	query := h.DB.Where("status IN ?", []string{models.ElectionStatusActive, models.ElectionStatusComplete})

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", term, term)
	}

	if err := query.Order("id ASC").Find(&elections).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil pemilihan", nil)
		return
	}
	response.JSONSuccess(c, elections, "")
}

/* Function 2: Get Admin Elections (semua termasuk inactive) */
func (h *ElectionHandler) GetAdminElections(c *gin.Context) {
	var elections []models.Election
	query := h.DB.Model(&models.Election{})

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", term, term)
	}

	if err := query.Order("id ASC").Find(&elections).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil pemilihan admin", nil)
		return
	}
	response.JSONSuccess(c, elections, "")
}

/* Function 3: Add Election */
func (h *ElectionHandler) AddElection(c *gin.Context) {
	var input ElectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	// Validasi Waktu Selesai > Waktu Mulai
	if !input.EndTime.After(input.StartTime) {
		response.JSONError(c, http.StatusBadRequest, "Waktu selesai pemilihan harus setelah waktu mulai", nil)
		return
	}

	// Validasi Waktu Selesai tidak boleh di masa lalu
	now := time.Now()
	if input.EndTime.Before(now) {
		response.JSONError(c, http.StatusBadRequest, "Waktu selesai pemilihan tidak boleh di masa lalu", nil)
		return
	}

	// Validasi Waktu Mulai tidak boleh di masa lalu (dengan toleransi 5 menit untuk pengisian form)
	if input.StartTime.Before(now.Add(-5 * time.Minute)) {
		response.JSONError(c, http.StatusBadRequest, "Waktu mulai pemilihan tidak boleh di masa lalu", nil)
		return
	}

	status := input.Status
	if status == "" {
		status = models.ElectionStatusInactive
	}
	if status != models.ElectionStatusInactive && status != models.ElectionStatusActive {
		response.JSONError(c, http.StatusBadRequest, "Status pemilihan baru hanya boleh 'inactive' atau 'active'", nil)
		return
	}

	newElection := models.Election{
		Name:        input.Name,
		Description: input.Description,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
		Status:      status,
	}

	if err := h.DB.Create(&newElection).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat pemilihan: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "election",
		EntityID:  newElection.ID,
		Details:   fmt.Sprintf("Membuat pemilihan baru: %s (Status: %s)", newElection.Name, newElection.Status),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, gin.H{"election_id": newElection.ID}, "Pemilihan dibuat")
}

/* Function 4: Update Election */
func (h *ElectionHandler) UpdateElection(c *gin.Context) {
	id := c.Param("id")
	var election models.Election
	if err := h.DB.First(&election, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
		return
	}

	var input ElectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	// Validasi Waktu Selesai > Waktu Mulai
	if !input.EndTime.After(input.StartTime) {
		response.JSONError(c, http.StatusBadRequest, "Waktu selesai pemilihan harus setelah waktu mulai", nil)
		return
	}

	now := time.Now()

	// Jika pemilihan masih berstatus inactive, waktu mulai & selesai tidak boleh di masa lalu
	if election.Status == models.ElectionStatusInactive {
		if input.EndTime.Before(now) {
			response.JSONError(c, http.StatusBadRequest, "Waktu selesai pemilihan tidak boleh di masa lalu", nil)
			return
		}
		if input.StartTime.Before(now.Add(-5 * time.Minute)) {
			response.JSONError(c, http.StatusBadRequest, "Waktu mulai pemilihan tidak boleh di masa lalu", nil)
			return
		}
	} else if election.Status == models.ElectionStatusActive {
		// Jika aktif, waktu selesai tidak boleh di masa lalu kecuali status diubah jadi complete
		if input.Status != models.ElectionStatusComplete && input.EndTime.Before(now) {
			response.JSONError(c, http.StatusBadRequest, "Waktu selesai pemilihan yang aktif tidak boleh di masa lalu", nil)
			return
		}
	}

	// Validasi transisi status
	targetStatus := input.Status
	if targetStatus == "" {
		targetStatus = election.Status
	}

	if targetStatus != models.ElectionStatusInactive && targetStatus != models.ElectionStatusActive && targetStatus != models.ElectionStatusComplete {
		response.JSONError(c, http.StatusBadRequest, "Status tidak valid. Pilihan status: 'inactive', 'active', 'complete'", nil)
		return
	}

	// Aturan 1: inactive TIDAK BOLEH langsung menjadi complete
	if election.Status == models.ElectionStatusInactive && targetStatus == models.ElectionStatusComplete {
		response.JSONError(c, http.StatusBadRequest, "Pemilihan berstatus inactive tidak dapat langsung diubah menjadi complete. Aktifkan pemilihan terlebih dahulu.", nil)
		return
	}

	// Aturan 2: complete tidak boleh diubah kembali ke inactive atau active
	if election.Status == models.ElectionStatusComplete && targetStatus != models.ElectionStatusComplete {
		response.JSONError(c, http.StatusBadRequest, "Pemilihan yang telah complete sudah final dan tidak dapat diubah kembali ke inactive atau active.", nil)
		return
	}

	election.Name = input.Name
	election.Description = input.Description
	election.StartTime = input.StartTime
	election.EndTime = input.EndTime
	election.Status = targetStatus

	if err := h.DB.Save(&election).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui pemilihan: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "election",
		EntityID:  election.ID,
		Details:   fmt.Sprintf("Memperbarui pemilihan: %s (Status: %s)", election.Name, election.Status),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, election, "Pemilihan diperbarui")
}

/* Function 5: Complete Election (Aksi Akhiri Pemilihan) */
func (h *ElectionHandler) CompleteElection(c *gin.Context) {
	id := c.Param("id")
	var election models.Election
	if err := h.DB.First(&election, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
		return
	}

	if election.Status == models.ElectionStatusInactive {
		response.JSONError(c, http.StatusBadRequest, "Pemilihan berstatus inactive tidak dapat langsung diakhiri. Aktifkan pemilihan terlebih dahulu.", nil)
		return
	}

	if election.Status == models.ElectionStatusComplete {
		response.JSONSuccess(c, election, "Pemilihan sudah berstatus complete")
		return
	}

	election.Status = models.ElectionStatusComplete
	if err := h.DB.Save(&election).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengakhiri pemilihan: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "election",
		EntityID:  election.ID,
		Details:   fmt.Sprintf("Mengakhiri pemilihan (status diubah ke complete): %s", election.Name),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, election, "Pemilihan berhasil diakhiri dan status diubah menjadi complete")
}

/* Function 6: Delete Election */
func (h *ElectionHandler) DeleteElection(c *gin.Context) {
	id := c.Param("id")

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Hapus ballots terkait election ini
		if err := tx.Where("election_id = ?", id).Delete(&models.Ballot{}).Error; err != nil {
			return err
		}
		// 2. Hapus voter logs terkait election ini
		if err := tx.Where("election_id = ?", id).Delete(&models.VoterLog{}).Error; err != nil {
			return err
		}
		// 3. Hapus kandidat di election ini
		if err := tx.Where("id_election = ?", id).Delete(&models.Candidate{}).Error; err != nil {
			return err
		}
		// 4. Hapus election
		if err := tx.Delete(&models.Election{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus pemilihan: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "election",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus pemilihan dengan ID: %s beserta seluruh relasinya", id),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Pemilihan berhasil dihapus")
}
