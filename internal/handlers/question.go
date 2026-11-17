package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type QuestionHandler struct {
	DB    *gorm.DB
	Redis *redis.Client
	Audit *services.AuditService
}

func NewQuestionHandler(db *gorm.DB, rdb *redis.Client) *QuestionHandler {
	return &QuestionHandler{
		DB:    db,
		Redis: rdb,
		Audit: services.NewAuditService(db),
	}
}

type QuestionInput struct {
	IDElection  string `json:"id_election" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	OrderNumber int    `json:"order_number"`
	IsRequired  *bool  `json:"is_required"`
}

// GetQuestionsByElection mengambil seluruh pertanyaan di bawah suatu pemilihan publik (active/complete) beserta opsi kandidatnya
func (h *QuestionHandler) GetQuestionsByElection(c *gin.Context) {
	h.getQuestionsByElection(c, true)
}

// GetAdminQuestionsByElection mengambil seluruh pertanyaan di bawah suatu pemilihan tanpa filter status (khusus admin)
func (h *QuestionHandler) GetAdminQuestionsByElection(c *gin.Context) {
	h.getQuestionsByElection(c, false)
}

func (h *QuestionHandler) getQuestionsByElection(c *gin.Context, publicOnly bool) {
	electionID := c.Param("id")
	if electionID == "" {
		electionID = c.Query("id_election")
	}

	if publicOnly {
		var election models.Election
		if err := h.DB.Select("id, status").First(&election, "id = ?", electionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
				return
			}
			response.JSONError(c, http.StatusInternalServerError, "Gagal memeriksa data pemilihan", nil)
			return
		}
		if !isPublicElectionStatus(election.Status) {
			response.JSONError(c, http.StatusForbidden, "Pertanyaan pemilihan belum tersedia untuk publik", nil)
			return
		}
	}

	var questions []models.Question
	err := h.DB.
		Preload("Candidates", func(db *gorm.DB) *gorm.DB {
			return db.Order("candidates.order_number ASC, candidates.id ASC")
		}).
		Where("id_election = ?", electionID).
		Order("order_number ASC, created_at ASC").
		Find(&questions).Error

	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil daftar pertanyaan", nil)
		return
	}

	response.JSONSuccess(c, questions, "")
}

// AddQuestion menambah pertanyaan baru pada suatu pemilihan
func (h *QuestionHandler) AddQuestion(c *gin.Context) {
	var input QuestionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	// Pastikan pemilihan ada
	var election models.Election
	if err := h.DB.First(&election, "id = ?", input.IDElection).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pemilihan tidak ditemukan", nil)
		return
	}

	orderNum := input.OrderNumber
	if orderNum <= 0 {
		var maxOrder int
		row := h.DB.Model(&models.Question{}).Where("id_election = ?", input.IDElection).Select("COALESCE(MAX(order_number), 0)").Row()
		_ = row.Scan(&maxOrder)
		orderNum = maxOrder + 1
	}

	isRequired := true
	if input.IsRequired != nil {
		isRequired = *input.IsRequired
	}

	question := models.Question{
		IDElection:  input.IDElection,
		Title:       input.Title,
		Description: input.Description,
		OrderNumber: orderNum,
		IsRequired:  isRequired,
	}

	if err := h.DB.Create(&question).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat pertanyaan", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "question",
		EntityID:  question.ID,
		Details:   fmt.Sprintf("Membuat pertanyaan '%s' pada pemilihan '%s'", question.Title, election.Name),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, question, "Pertanyaan berhasil dibuat")
}

// UpdateQuestion memperbarui data pertanyaan
func (h *QuestionHandler) UpdateQuestion(c *gin.Context) {
	id := c.Param("id")
	var question models.Question
	if err := h.DB.First(&question, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pertanyaan tidak ditemukan", nil)
		return
	}

	var input QuestionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	question.Title = input.Title
	question.Description = input.Description
	if input.OrderNumber > 0 {
		question.OrderNumber = input.OrderNumber
	}
	if input.IsRequired != nil {
		question.IsRequired = *input.IsRequired
	}

	if err := h.DB.Save(&question).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui pertanyaan", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "question",
		EntityID:  question.ID,
		Details:   fmt.Sprintf("Memperbarui pertanyaan '%s'", question.Title),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, question, "Pertanyaan berhasil diperbarui")
}

// DeleteQuestion menghapus pertanyaan
func (h *QuestionHandler) DeleteQuestion(c *gin.Context) {
	id := c.Param("id")
	var question models.Question
	if err := h.DB.First(&question, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pertanyaan tidak ditemukan", nil)
		return
	}

	var candidateIDs []string
	_ = h.DB.Model(&models.Candidate{}).Where("id_question = ?", id).Pluck("id", &candidateIDs).Error

	tx := h.DB.Begin()
	// Hapus suara ballot terkait pertanyaan ini
	if err := tx.Where("question_id = ?", id).Delete(&models.Ballot{}).Error; err != nil {
		tx.Rollback()
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus suara terkait", nil)
		return
	}
	// Hapus kandidat terkait
	if err := tx.Where("id_question = ?", id).Delete(&models.Candidate{}).Error; err != nil {
		tx.Rollback()
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus opsi kandidat terkait", nil)
		return
	}
	// Hapus pertanyaan
	if err := tx.Delete(&question).Error; err != nil {
		tx.Rollback()
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus pertanyaan", nil)
		return
	}
	if err := tx.Commit().Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menyimpan penghapusan pertanyaan", nil)
		return
	}

	removeCandidateStatsFields(c.Request.Context(), h.Redis, question.IDElection, candidateIDs...)

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "question",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus pertanyaan '%s'", question.Title),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Pertanyaan berhasil dihapus")
}
