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

type CandidateHandler struct {
	DB    *gorm.DB
	Audit *services.AuditService
}

func NewCandidateHandler(db *gorm.DB) *CandidateHandler {
	return &CandidateHandler{
		DB:    db,
		Audit: services.NewAuditService(db),
	}
}

type CandidateInput struct {
	IDUser     string `json:"id_user" binding:"required"`
	Vision     string `json:"vision" binding:"required"`
	Mission    string `json:"mission" binding:"required"`
	Initials   string `json:"initials" binding:"required"`
	IDElection string `json:"id_election" binding:"required"`
}

type CandidateResponse struct {
	ID           string `json:"id"`
	IDUser       string `json:"id_user"`
	IDElection   string `json:"id_election"`
	Initials     string `json:"initials"`
	UserName     string `json:"user_name"`
	BatchName    string `json:"batch_name"`
	BatchNumber  string `json:"batch_number"`
	Vision       string `json:"vision"`
	Mission      string `json:"mission"`
	ElectionName string `json:"election_name"`
}

/* Function 1: Get All Candidates */
func (h *CandidateHandler) GetCandidates(c *gin.Context) {
	var responses []CandidateResponse

	query := h.DB.Model(&models.Candidate{}).
		Select(`
			candidates.id,
			candidates.id_user,
			candidates.id_election,
			candidates.initials, 
			candidates.vision, 
			candidates.mission, 
			users.name as user_name, 
			batches.number as batch_number,
			batches.name as batch_name,
			elections.name as election_name
		`).
		Joins("left join elections on elections.id = candidates.id_election").
		Joins("left join users on users.id = candidates.id_user").
		Joins("left join batches on batches.id = users.id_batch").
		Where("elections.deleted_at IS NULL")

	// Filter berdasarkan ID Pemilihan
	if electionID := c.Query("election_id"); electionID != "" {
		query = query.Where("candidates.id_election = ?", electionID)
	} else if electionID := c.Query("id_election"); electionID != "" {
		query = query.Where("candidates.id_election = ?", electionID)
	}

	// Filter berdasarkan ID Angkatan
	if batchID := c.Query("batch_id"); batchID != "" {
		query = query.Where("users.id_batch = ?", batchID)
	}

	// Filter berdasarkan Nama Angkatan
	if batchName := c.Query("batch_name"); batchName != "" {
		query = query.Where("batches.name ILIKE ?", "%"+batchName+"%")
	}

	// Filter pencarian (Nama Kandidat / Inisial / Visi / Misi)
	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("users.name ILIKE ? OR candidates.initials ILIKE ? OR candidates.vision ILIKE ?", term, term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("users.name ILIKE ? OR candidates.initials ILIKE ? OR candidates.vision ILIKE ?", term, term, term)
	}

	err := query.Order("candidates.id ASC").Scan(&responses).Error
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data kandidat", nil)
		return
	}

	response.JSONSuccess(c, responses, "")
}

/* Function 2: Add Candidate */
func (h *CandidateHandler) AddCandidate(c *gin.Context) {
	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	candidate := models.Candidate{
		IDUser:     input.IDUser,
		Vision:     input.Vision,
		Mission:    input.Mission,
		Initials:   input.Initials,
		IDElection: input.IDElection,
	}

	if err := h.DB.Create(&candidate).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat kandidat", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "candidate",
		EntityID:  candidate.ID,
		Details:   fmt.Sprintf("Mendaftarkan kandidat: Inisial '%s' pada pemilihan ID '%s'", candidate.Initials, candidate.IDElection),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, gin.H{"candidate_id": candidate.ID}, "Kandidat dibuat")
}

/* Function 3: Update Candidate */
func (h *CandidateHandler) UpdateCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate
	if err := h.DB.First(&candidate, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Kandidat tidak ditemukan", nil)
		return
	}

	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	candidate.IDUser = input.IDUser
	candidate.Vision = input.Vision
	candidate.Mission = input.Mission
	candidate.Initials = input.Initials
	candidate.IDElection = input.IDElection

	if err := h.DB.Save(&candidate).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui kandidat", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "candidate",
		EntityID:  candidate.ID,
		Details:   fmt.Sprintf("Memperbarui data kandidat: Inisial '%s'", candidate.Initials),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Kandidat diperbarui")
}

/* Function 4: Delete Candidate */
func (h *CandidateHandler) DeleteCandidate(c *gin.Context) {
	id := c.Param("id")

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Hapus surat suara (ballots) terkait kandidat ini
		if err := tx.Where("candidate_id = ?", id).Delete(&models.Ballot{}).Error; err != nil {
			return err
		}
		// 2. Hapus kandidat
		if err := tx.Delete(&models.Candidate{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus kandidat: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "candidate",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus kandidat dengan ID: %s", id),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Kandidat berhasil dihapus")
}
