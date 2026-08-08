package handlers

import (
	"net/http"
	"strconv"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BallotHandler struct {
	DB      *gorm.DB
	Redis   *redis.Client
	Service *services.BallotService
}

func NewBallotHandler(db *gorm.DB, rdb *redis.Client) *BallotHandler {
	return &BallotHandler{
		DB:      db,
		Redis:   rdb,
		Service: services.NewBallotService(db, rdb),
	}
}

type BallotInput struct {
	ElectionID  uint `json:"election_id" binding:"required"`
	CandidateID uint `json:"candidate_id" binding:"required"`
}

func (h *BallotHandler) CastBallot(c *gin.Context) {
	var input BallotInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.JSONError(c, http.StatusUnauthorized, "Anda harus login untuk melakukan voting", nil)
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok || userID == 0 {
		response.JSONError(c, http.StatusUnauthorized, "Sesi login tidak valid", nil)
		return
	}

	job, err := h.Service.PrepareJob(c.Request.Context(), userID, input.ElectionID, input.CandidateID)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	if err := h.Service.Enqueue(c.Request.Context(), job); err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengirim ballot ke antrean", nil)
		return
	}

	response.JSONCreated(c, gin.H{
		"receipt_code": job.ReceiptCode,
		"queued":       true,
	}, "Ballot berhasil masuk antrean")
}

func (h *BallotHandler) GetBallots(c *gin.Context) {
	var ballots []models.Ballot
	query := h.DB.Preload("Election").Preload("Candidate").Preload("Batch").Order("created_at DESC")

	if electionID := c.Query("election_id"); electionID != "" {
		if parsedElectionID, err := strconv.ParseUint(electionID, 10, 64); err == nil {
			query = query.Where("election_id = ?", parsedElectionID)
		}
	}

	if err := query.Find(&ballots).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil ballot", nil)
		return
	}

	response.JSONSuccess(c, ballots, "")
}
