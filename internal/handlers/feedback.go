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

type FeedbackHandler struct {
	DB    *gorm.DB
	Audit *services.AuditService
}

func NewFeedbackHandler(db *gorm.DB) *FeedbackHandler {
	return &FeedbackHandler{
		DB:    db,
		Audit: services.NewAuditService(db),
	}
}

// GetFeedbacksByElection mengambil seluruh kritik & saran anonim untuk pemilihan tertentu
func (h *FeedbackHandler) GetFeedbacksByElection(c *gin.Context) {
	electionID := c.Param("id")
	if electionID == "" {
		electionID = c.Query("election_id")
	}

	var feedbacks []models.Feedback
	err := h.DB.
		Where("election_id = ?", electionID).
		Order("created_at DESC").
		Find(&feedbacks).Error

	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil kritik dan saran", nil)
		return
	}

	response.JSONSuccess(c, feedbacks, "")
}

// DeleteFeedback menghapus satu kritik/saran oleh admin
func (h *FeedbackHandler) DeleteFeedback(c *gin.Context) {
	id := c.Param("id")
	var feedback models.Feedback
	if err := h.DB.First(&feedback, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Kritik/saran tidak ditemukan", nil)
		return
	}

	if err := h.DB.Delete(&feedback).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus kritik/saran", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "feedback",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus satu pesan kritik/saran pada pemilihan '%s'", feedback.ElectionID),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Kritik/saran berhasil dihapus")
}
