package handlers

import (
	"context"
	"errors"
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
	ElectionID  string              `json:"election_id" binding:"required"`
	Votes       []services.VoteItem `json:"votes"`
	CandidateID string              `json:"candidate_id"`
	Feedback    string              `json:"feedback"`
}

func (h *BallotHandler) CastBallot(c *gin.Context) {
	var input BallotInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.JSONError(c, http.StatusUnauthorized, "Anda harus login untuk melakukan voting", nil)
		return
	}

	userID, ok := userIDValue.(string)
	if !ok || strings.TrimSpace(userID) == "" {
		response.JSONError(c, http.StatusUnauthorized, "Sesi login tidak valid", nil)
		return
	}

	votes := input.Votes
	if len(votes) == 0 && input.CandidateID != "" {
		votes = []services.VoteItem{{CandidateID: input.CandidateID}}
	}

	receiptCode, err := h.Service.CastMultiVote(c.Request.Context(), userID, input.ElectionID, votes, input.Feedback)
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
	query := h.DB.Preload("Election").Preload("Question").Preload("Candidate").Preload("Batch")

	if electionID := strings.TrimSpace(c.Query("election_id")); electionID != "" {
		query = query.Where("election_id = ?", electionID)
	}

	if questionID := strings.TrimSpace(c.Query("question_id")); questionID != "" {
		query = query.Where("question_id = ?", questionID)
	}

	if candidateID := strings.TrimSpace(c.Query("candidate_id")); candidateID != "" {
		query = query.Where("candidate_id = ?", candidateID)
	}

	if batchID := strings.TrimSpace(c.Query("batch_id")); batchID != "" {
		query = query.Where("batch_id = ?", batchID)
	}

	if err := query.Order("id ASC").Find(&ballots).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil ballot", nil)
		return
	}

	response.JSONSuccess(c, ballots, "")
}

func (h *BallotHandler) GetResults(c *gin.Context) {
	h.getResults(c, true)
}

func (h *BallotHandler) GetAdminResults(c *gin.Context) {
	h.getResults(c, false)
}

func (h *BallotHandler) getResults(c *gin.Context, publicOnly bool) {
	electionID := c.Param("id")
	if electionID == "" {
		electionID = c.Param("election_id")
	}
	if electionID == "" {
		response.JSONError(c, http.StatusBadRequest, "id pemilihan diperlukan", nil)
		return
	}

	var election models.Election
	if err := h.DB.First(&election, "id = ?", electionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
			return
		}
		response.JSONError(c, http.StatusInternalServerError, "Gagal memeriksa data pemilihan", nil)
		return
	}

	if publicOnly && !isPublicElectionStatus(election.Status) {
		response.JSONError(c, http.StatusForbidden, "Hasil pemilihan belum tersedia untuk publik", nil)
		return
	}

	statsKey := electionStatsKey(electionID)
	var results map[string]string
	if h.Redis != nil {
		var err error
		results, err = h.Redis.HGetAll(c.Request.Context(), statsKey).Result()
		if err != nil && err != redis.Nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil statistik", nil)
			return
		}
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

	// Fallback ke PostgreSQL jika Redis kosong
	if len(parsedResults) == 0 {
		type ResultCount struct {
			CandidateID string `gorm:"column:candidate_id"`
			Count       int    `gorm:"column:count"`
		}
		var counts []ResultCount
		h.DB.Model(&models.Ballot{}).
			Select("candidate_id, count(*) as count").
			Where("election_id = ?", electionID).
			Group("candidate_id").
			Scan(&counts)

		for _, item := range counts {
			parsedResults[item.CandidateID] = item.Count
		}
	}

	response.JSONSuccess(c, parsedResults, "Statistik real-time")
}

// GetMyVotedElections mengembalikan daftar ID pemilihan yang sudah pernah diikuti oleh pemilih yang sedang login.
func (h *BallotHandler) GetMyVotedElections(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	userID, ok := userIDVal.(string)
	if !exists || !ok || strings.TrimSpace(userID) == "" {
		response.JSONError(c, http.StatusUnauthorized, "Sesi login tidak valid", nil)
		return
	}

	electionIDs := make([]string, 0)
	if err := h.DB.Model(&models.VoterLog{}).
		Where("user_id = ?", userID).
		Pluck("election_id", &electionIDs).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil riwayat partisipasi pemilihan", nil)
		return
	}

	response.JSONSuccess(c, electionIDs, "")
}

func isPublicElectionStatus(status string) bool {
	return status == models.ElectionStatusActive || status == models.ElectionStatusComplete
}

func electionStatsKey(electionID string) string {
	return "election:" + electionID + ":stats"
}

func candidateStatsField(candidateID string) string {
	return "candidate:" + candidateID
}

func clearElectionStatsCache(ctx context.Context, rdb *redis.Client, electionIDs ...string) {
	if rdb == nil || len(electionIDs) == 0 {
		return
	}
	keys := make([]string, 0, len(electionIDs))
	for _, id := range electionIDs {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			keys = append(keys, electionStatsKey(trimmed))
		}
	}
	if len(keys) > 0 {
		_ = rdb.Del(ctx, keys...).Err()
	}
}

func removeCandidateStatsFields(ctx context.Context, rdb *redis.Client, electionID string, candidateIDs ...string) {
	if rdb == nil || strings.TrimSpace(electionID) == "" || len(candidateIDs) == 0 {
		return
	}
	fields := make([]string, 0, len(candidateIDs))
	for _, cid := range candidateIDs {
		if trimmed := strings.TrimSpace(cid); trimmed != "" {
			fields = append(fields, candidateStatsField(trimmed))
		}
	}
	if len(fields) > 0 {
		_ = rdb.HDel(ctx, electionStatsKey(electionID), fields...).Err()
	}
}
