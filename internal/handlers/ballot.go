package handlers

import (
	"net/http"
	"strconv"
	"strings"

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

	receiptCode, err := h.Service.CastVote(c.Request.Context(), userID, input.ElectionID, input.CandidateID)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(err.Error(), "gagal") {
			statusCode = http.StatusInternalServerError
		}
		response.JSONError(c, statusCode, err.Error(), nil)
		return
	}

	response.JSONCreated(c, gin.H{
		"receipt_code": receiptCode,
		"queued":       true,
	}, "Ballot berhasil masuk antrean")
}

func (h *BallotHandler) GetBallots(c *gin.Context) {
	var ballots []models.Ballot
	query := h.DB.Preload("Election").Preload("Candidate").Preload("Batch")

	if electionID := c.Query("election_id"); electionID != "" {
		if parsedElectionID, err := strconv.ParseUint(electionID, 10, 64); err == nil {
			query = query.Where("election_id = ?", parsedElectionID)
		}
	}

	if candidateID := c.Query("candidate_id"); candidateID != "" {
		if parsedCandidateID, err := strconv.ParseUint(candidateID, 10, 64); err == nil {
			query = query.Where("candidate_id = ?", parsedCandidateID)
		}
	}

	if batchID := c.Query("batch_id"); batchID != "" {
		if parsedBatchID, err := strconv.ParseUint(batchID, 10, 64); err == nil {
			query = query.Where("batch_id = ?", parsedBatchID)
		}
	}

	if err := query.Find(&ballots).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil ballot", nil)
		return
	}

	response.JSONSuccess(c, ballots, "")
}

func (h *BallotHandler) GetResults(c *gin.Context) {
	electionID := c.Param("election_id")
	if electionID == "" {
		response.JSONError(c, http.StatusBadRequest, "election_id diperlukan", nil)
		return
	}

	statsKey := "election:" + electionID + ":stats"
	results, err := h.Redis.HGetAll(c.Request.Context(), statsKey).Result()
	if err != nil && err != redis.Nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil statistik", nil)
		return
	}

	// Parsing keys "candidate:X" -> count
	parsedResults := make(map[string]int)
	for k, v := range results {
		if strings.HasPrefix(k, "candidate:") {
			candidateIDStr := strings.TrimPrefix(k, "candidate:")
			count, _ := strconv.Atoi(v)
			parsedResults[candidateIDStr] = count
		}
	}

	response.JSONSuccess(c, parsedResults, "Statistik real-time")
}
