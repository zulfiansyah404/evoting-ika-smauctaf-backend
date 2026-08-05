package handlers

import (
	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"fmt"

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

/* Function 1: Get All Candidates */
func (h *CandidateHandler) GetCandidates(c *gin.Context) {
	var candidates []models.Candidate
	if err := h.DB.Find(&candidates).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil kandidat", nil)
		return
	}
	response.JSONSuccess(c, candidates, "")
}

/* Function 2: Add Candidate */
func (h *CandidateHandler) AddCandidate(c *gin.Context) {
	var newCandidate models.Candidate
	if err := c.ShouldBindJSON(&newCandidate); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}
    fmt.Println("New Candidate:", newCandidate) // Debugging line   
	h.DB.Create(&newCandidate)
	response.JSONCreated(c, gin.H{"candidate_id": newCandidate.ID}, "Kandidat dibuat")
}

/* Function 3: Update Candidate */
func (h *CandidateHandler) UpdateCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate
	if err := h.DB.First(&candidate, id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Kandidat tidak ditemukan", nil)
		return
	}

	if err := c.ShouldBindJSON(&candidate); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	h.DB.Save(&candidate)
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
