package handlers

import (
	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"

	// "evoting-ika-smauctaf-backend/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ElectionHandler struct {
	DB *gorm.DB
}

func NewElectionHandler(db *gorm.DB) *ElectionHandler {
	return &ElectionHandler{DB: db}
}

/* Function 1: Get All Elections */
func (h *ElectionHandler) GetElections(c *gin.Context) {
	var elections []models.Election
	if err := h.DB.Find(&elections).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil pemilihan", nil)
		return
	}
	response.JSONSuccess(c, elections, "")
}

/* Function 2: Add Election */
func (h *ElectionHandler) AddElection(c *gin.Context) {
	var newElection models.Election
	if err := c.ShouldBindJSON(&newElection); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}
	h.DB.Create(&newElection)
	response.JSONCreated(c, gin.H{"election_id": newElection.ID}, "Pemilihan dibuat")
}

/* Function 3: Update Election */
func (h *ElectionHandler) UpdateElection(c *gin.Context) {
	id := c.Param("id")
	var election models.Election
	if err := h.DB.First(&election, id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
		return
	}

	if err := c.ShouldBindJSON(&election); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	h.DB.Save(&election)
	response.JSONSuccess(c, nil, "Pemilihan diperbarui")
}

/* Function 4: Delete Election */
func (h *ElectionHandler) DeleteElection(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&models.Election{}, id).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus pemilihan", nil)
		return
	}
	response.JSONSuccess(c, nil, "Pemilihan dihapus")
}
