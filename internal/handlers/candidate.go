package handlers

import (
	"fmt"
	"log"
	"math"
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

type CandidateHandler struct {
	DB    *gorm.DB
	Redis *redis.Client
	Audit *services.AuditService
}

func NewCandidateHandler(db *gorm.DB, rdb *redis.Client) *CandidateHandler {
	return &CandidateHandler{
		DB:    db,
		Redis: rdb,
		Audit: services.NewAuditService(db),
	}
}

type CandidateInput struct {
	IDElection  string  `json:"id_election" binding:"required"`
	IDQuestion  *string `json:"id_question"`
	Label       string  `json:"label"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
	OrderNumber int     `json:"order_number"`
	IDUser      *string `json:"id_user"`
	Vision      string  `json:"vision"`
	Mission     string  `json:"mission"`
	Initials    string  `json:"initials"`
}

type CandidateResponse struct {
	ID            string  `json:"id"`
	IDElection    string  `json:"id_election"`
	IDQuestion    *string `json:"id_question"`
	QuestionTitle string  `json:"question_title"`
	Label         string  `json:"label"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	ImageURL      string  `json:"image_url"`
	OrderNumber   int     `json:"order_number"`
	IDUser        *string `json:"id_user"`
	UserName      string  `json:"user_name"`
	BatchName     string  `json:"batch_name"`
	BatchNumber   string  `json:"batch_number"`
	Initials      string  `json:"initials"`
	Vision        string  `json:"vision"`
	Mission       string  `json:"mission"`
	ElectionName  string  `json:"election_name"`
}

/* Function 1: Get Public Candidates (hanya pemilihan active dan complete) */
func (h *CandidateHandler) GetCandidates(c *gin.Context) {
	h.getCandidates(c, true)
}

/* Function 1b: Get Admin Candidates (semua status pemilihan) */
func (h *CandidateHandler) GetAdminCandidates(c *gin.Context) {
	h.getCandidates(c, false)
}

func (h *CandidateHandler) getCandidates(c *gin.Context, publicOnly bool) {
	var responses []CandidateResponse

	query := h.DB.Model(&models.Candidate{}).
		Select(`
			candidates.id,
			candidates.id_election,
			candidates.id_question,
			COALESCE(questions.title, 'Pertanyaan Utama') as question_title,
			candidates.id_user,
			candidates.label,
			COALESCE(NULLIF(candidates.label, ''), users.name, 'Pilihan') as name,
			candidates.description,
			candidates.image_url,
			candidates.order_number,
			candidates.initials, 
			candidates.vision, 
			candidates.mission, 
			users.name as user_name, 
			batches.number as batch_number,
			batches.name as batch_name,
			elections.name as election_name
		`).
		Joins("left join elections on elections.id = candidates.id_election").
		Joins("left join questions on questions.id = candidates.id_question").
		Joins("left join users on users.id = candidates.id_user").
		Joins("left join batches on batches.id = users.id_batch").
		Where("elections.deleted_at IS NULL")

	if publicOnly {
		query = query.Where("elections.status IN ?", []string{models.ElectionStatusActive, models.ElectionStatusComplete})
	}

	// Filter berdasarkan ID Pemilihan
	if electionID := c.Query("election_id"); electionID != "" {
		query = query.Where("candidates.id_election = ?", electionID)
	} else if electionID := c.Query("id_election"); electionID != "" {
		query = query.Where("candidates.id_election = ?", electionID)
	}

	// Filter berdasarkan ID Pertanyaan
	if questionID := c.Query("question_id"); questionID != "" {
		query = query.Where("candidates.id_question = ?", questionID)
	} else if questionID := c.Query("id_question"); questionID != "" {
		query = query.Where("candidates.id_question = ?", questionID)
	}

	// Filter berdasarkan ID Angkatan
	if batchID := c.Query("batch_id"); batchID != "" {
		query = query.Where("users.id_batch = ?", batchID)
	}

	// Filter berdasarkan Nama Angkatan
	if batchName := c.Query("batch_name"); batchName != "" {
		query = query.Where("batches.name ILIKE ?", "%"+batchName+"%")
	}

	// Filter pencarian (Label Opsi / Deskripsi / Nama Kandidat / Inisial)
	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("candidates.label ILIKE ? OR candidates.description ILIKE ? OR users.name ILIKE ? OR candidates.initials ILIKE ?", term, term, term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("candidates.label ILIKE ? OR candidates.description ILIKE ? OR users.name ILIKE ? OR candidates.initials ILIKE ?", term, term, term, term)
	}

	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	allStr := c.Query("all")

	// If no pagination params or all=true, return all (backward-compatible)
	if allStr == "true" || (pageStr == "" && limitStr == "") {
		err := query.Order("candidates.order_number ASC, candidates.id ASC").Scan(&responses).Error
		if err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pilihan", nil)
			return
		}
		response.JSONSuccess(c, responses, "")
		return
	}

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	limit := 10
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	if err := query.Count(&total).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghitung total data pilihan", nil)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	err := query.Order("candidates.order_number ASC, candidates.id ASC").Limit(limit).Offset(offset).Scan(&responses).Error
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pilihan", nil)
		return
	}

	response.JSONPaginated(c, responses, response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, "")
}

/* Function 2: Add Candidate */
func (h *CandidateHandler) AddCandidate(c *gin.Context) {
	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	label := input.Label
	if label == "" {
		label = input.Name
	}

	var userIDPtr *string
	if input.IDUser != nil && *input.IDUser != "" {
		userIDPtr = input.IDUser
		if label == "" {
			var u models.User
			if err := h.DB.First(&u, "id = ?", *input.IDUser).Error; err == nil {
				label = u.Name
			}
		}
	}

	if label == "" {
		response.JSONError(c, http.StatusBadRequest, "Label atau nama pilihan harus diisi", nil)
		return
	}

	initials := input.Initials
	if initials == "" {
		if len(label) >= 2 {
			initials = label[:2]
		} else {
			initials = label
		}
	}

	orderNum := input.OrderNumber
	if orderNum <= 0 {
		var count int64
		h.DB.Model(&models.Candidate{}).Where("id_election = ?", input.IDElection).Count(&count)
		orderNum = int(count) + 1
	}

	var questionIDPtr *string
	if input.IDQuestion != nil && *input.IDQuestion != "" {
		questionIDPtr = input.IDQuestion
	} else {
		var firstQ models.Question
		if err := h.DB.Where("id_election = ?", input.IDElection).Order("order_number ASC, created_at ASC").First(&firstQ).Error; err == nil {
			questionIDPtr = &firstQ.ID
		}
	}

	candidate := models.Candidate{
		IDElection:  input.IDElection,
		IDQuestion:  questionIDPtr,
		Label:       label,
		Description: input.Description,
		ImageURL:    input.ImageURL,
		OrderNumber: orderNum,
		IDUser:      userIDPtr,
		Vision:      input.Vision,
		Mission:     input.Mission,
		Initials:    initials,
	}

	if err := h.DB.Create(&candidate).Error; err != nil {
		log.Printf("[ERROR] Gagal membuat pilihan di database: %v", err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat membuat pilihan suara", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "candidate",
		EntityID:  candidate.ID,
		Details:   fmt.Sprintf("Mendaftarkan pilihan '%s' pada pemilihan ID '%s'", candidate.Label, candidate.IDElection),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, gin.H{"candidate_id": candidate.ID}, "Pilihan berhasil dibuat")
}

/* Function 3: Update Candidate */
func (h *CandidateHandler) UpdateCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate
	if err := h.DB.First(&candidate, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pilihan tidak ditemukan", nil)
		return
	}

	var input CandidateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	label := input.Label
	if label == "" {
		label = input.Name
	}
	if label != "" {
		candidate.Label = label
	}

	if input.IDUser != nil {
		if *input.IDUser == "" {
			candidate.IDUser = nil
		} else {
			candidate.IDUser = input.IDUser
		}
	}

	if input.Description != "" {
		candidate.Description = input.Description
	}
	if input.ImageURL != "" {
		candidate.ImageURL = input.ImageURL
	}
	if input.OrderNumber > 0 {
		candidate.OrderNumber = input.OrderNumber
	}
	if input.Vision != "" {
		candidate.Vision = input.Vision
	}
	if input.Mission != "" {
		candidate.Mission = input.Mission
	}
	if input.Initials != "" {
		candidate.Initials = input.Initials
	}
	if input.IDElection != "" {
		candidate.IDElection = input.IDElection
	}
	if input.IDQuestion != nil {
		if *input.IDQuestion == "" {
			candidate.IDQuestion = nil
		} else {
			candidate.IDQuestion = input.IDQuestion
		}
	}

	if err := h.DB.Save(&candidate).Error; err != nil {
		log.Printf("[ERROR] Gagal memperbarui pilihan ID %s di database: %v", candidate.ID, err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat memperbarui pilihan suara", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "candidate",
		EntityID:  candidate.ID,
		Details:   fmt.Sprintf("Memperbarui pilihan '%s' (ID: %s)", candidate.Label, candidate.ID),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Pilihan berhasil diperbarui")
}

/* Function 4: Delete Candidate */
func (h *CandidateHandler) DeleteCandidate(c *gin.Context) {
	id := c.Param("id")

	var candidate models.Candidate
	_ = h.DB.Select("id, id_election").First(&candidate, "id = ?", id).Error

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
		log.Printf("[ERROR] Gagal menghapus pilihan ID %s di database: %v", id, err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat menghapus pilihan suara", nil)
		return
	}

	if candidate.IDElection != "" {
		removeCandidateStatsFields(c.Request.Context(), h.Redis, candidate.IDElection, id)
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

/* Function 5: Bulk Delete Candidates */
func (h *CandidateHandler) BulkDeleteCandidates(c *gin.Context) {
	var input BulkDeleteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: daftar ID diperlukan", nil)
		return
	}

	var validIDs []string
	for _, id := range input.IDs {
		trimmed := strings.TrimSpace(id)
		if trimmed != "" {
			validIDs = append(validIDs, trimmed)
		}
	}

	if len(validIDs) == 0 {
		response.JSONError(c, http.StatusBadRequest, "Tidak ada ID pilihan suara yang valid", nil)
		return
	}

	var targets []models.Candidate
	_ = h.DB.Select("id, id_election").Where("id IN ?", validIDs).Find(&targets).Error

	var rowsAffected int64
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Hapus surat suara (ballots) terkait kandidat-kandidat ini
		if err := tx.Where("candidate_id IN ?", validIDs).Delete(&models.Ballot{}).Error; err != nil {
			return err
		}
		// 2. Hapus kandidat
		res := tx.Where("id IN ?", validIDs).Delete(&models.Candidate{})
		if res.Error != nil {
			return res.Error
		}
		rowsAffected = res.RowsAffected
		return nil
	})

	if err != nil {
		log.Printf("[ERROR] Gagal menghapus batch pilihan suara di database: %v", err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat menghapus daftar pilihan suara", nil)
		return
	}

	byElection := make(map[string][]string)
	for _, cand := range targets {
		if cand.IDElection != "" {
			byElection[cand.IDElection] = append(byElection[cand.IDElection], cand.ID)
		}
	}
	for electionID, candIDs := range byElection {
		removeCandidateStatsFields(c.Request.Context(), h.Redis, electionID, candIDs...)
	}

	actorID, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "candidate",
		Details:   fmt.Sprintf("Menghapus %d pilihan suara sekaligus", rowsAffected),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, gin.H{"deleted_count": rowsAffected}, fmt.Sprintf("%d pilihan suara berhasil dihapus", rowsAffected))
}
