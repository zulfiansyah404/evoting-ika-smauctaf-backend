package handlers

import (
	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"

	// "evoting-ika-smauctaf-backend/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CandidateHandler struct {
	DB *gorm.DB
}

func NewCandidateHandler(db *gorm.DB) *CandidateHandler {
	return &CandidateHandler{DB: db}
}

type CandidateInput struct {
	IDUser     uint   `json:"id_user" binding:"required"`
	Vision   string `json:"vision" binding:"required"`
	Mission  string `json:"mission" binding:"required"`
	Initials string `json:"initials" binding:"required"`
	IDElection uint   `json:"id_election" binding:"required"`
}

type CandidateResponse struct {
	ID           uint   `json:"id"`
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

	// Melakukan query dengan memilih kolom spesifik dan menggunakan JOIN
	err := h.DB.Model(&models.Candidate{}).
		Select(`
			users.name as user_name, 
			batches.number as batch_number,
			batches.name as batch_name,
			candidates.id, 
			candidates.initials, 
			candidates.vision, 
			candidates.mission, 
			elections.name as election_name
		`).
		Joins("left join elections on elections.id = candidates.id_election").
		Joins("left join users on users.id = candidates.id_user").
		Joins("left join batches on batches.id = users.id_batch").
		Scan(&responses).Error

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
		Vision:   input.Vision,
		Mission:  input.Mission,
		Initials: input.Initials,
		IDElection: input.IDElection,
	}
	
	if err := h.DB.Create(&candidate).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat kandidat", nil)
		return
	}
	response.JSONCreated(c, gin.H{"candidate_id": candidate.ID}, "Kandidat dibuat")
}

/* Function 3: Update Candidate */
func (h *CandidateHandler) UpdateCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate
	if err := h.DB.First(&candidate, id).Error; err != nil {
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
	response.JSONSuccess(c, nil, "Kandidat diperbarui")
}

/* Function 4: Delete Candidate */
func (h *CandidateHandler) DeleteCandidate(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&models.Candidate{}, id).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus kandidat", nil)
		return
	}
	response.JSONSuccess(c, nil, "Kandidat dihapus")
}