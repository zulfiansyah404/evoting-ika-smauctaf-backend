package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type ValidateActivationInput struct {
	Token string `json:"token" binding:"required"`
}

type ActivateAccountInput struct {
	Token           string `json:"token" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password"`
}

type BulkActivationLinksInput struct {
	IDs     []string `json:"ids"`
	IDBatch string   `json:"id_batch"`
}

func respondActivationError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, services.ErrUserNotFound):
		response.JSONError(c, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, services.ErrAdminNotEligible), errors.Is(err, services.ErrForbiddenRole):
		response.JSONError(c, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, services.ErrUserAlreadyActivated):
		response.JSONError(c, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, services.ErrInvalidActivationToken), errors.Is(err, services.ErrPasswordTooShort):
		response.JSONError(c, http.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, services.ErrActivationTokenExpired),
		errors.Is(err, services.ErrActivationTokenUsed),
		errors.Is(err, services.ErrActivationTokenRevoked):
		response.JSONError(c, http.StatusGone, err.Error(), nil)
	default:
		log.Printf("[ERROR] %s: %v", fallbackMsg, err)
		response.JSONError(c, http.StatusInternalServerError, fallbackMsg, nil)
	}
}

/* POST /api/activate/validate (Publik) */
func (h *UserHandler) ValidateActivationToken(c *gin.Context) {
	var input ValidateActivationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Token aktivasi wajib diisi", nil)
		return
	}

	preview, err := h.Activation.ValidateToken(c.Request.Context(), input.Token)
	if err != nil {
		respondActivationError(c, err, "Gagal memverifikasi tautan aktivasi")
		return
	}

	response.JSONSuccess(c, preview, "Tautan aktivasi valid")
}

/* POST /api/activate (Publik) */
func (h *UserHandler) ActivateAccount(c *gin.Context) {
	var input ActivateAccountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Token dan kata sandi baru wajib diisi", nil)
		return
	}

	if input.ConfirmPassword != "" && input.Password != input.ConfirmPassword {
		response.JSONError(c, http.StatusBadRequest, "Konfirmasi kata sandi tidak cocok", nil)
		return
	}

	user, err := h.Activation.ActivateAccount(c.Request.Context(), input.Token, input.Password)
	if err != nil {
		respondActivationError(c, err, "Terjadi kesalahan sistem saat mengaktifkan akun")
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    &user.ID,
		UserName:  user.Name,
		UserRole:  user.Role,
		Action:    "ACTIVATE_ACCOUNT",
		Entity:    "user",
		EntityID:  user.ID,
		Details:   fmt.Sprintf("Pengguna '%s' (%s) berhasil mengaktifkan akun pertama kali", user.Name, user.Role),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, gin.H{
		"user_id": user.ID,
		"name":    user.Name,
	}, "Akun berhasil diaktivasi. Silakan masuk dengan kata sandi baru Anda.")
}

/* POST /api/admin/user/:id/activation-link (Admin & Operator) */
func (h *UserHandler) GenerateActivationLink(c *gin.Context) {
	targetID := strings.TrimSpace(c.Param("id"))
	if targetID == "" {
		response.JSONError(c, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	result, err := h.Activation.GenerateForUser(c.Request.Context(), targetID, actorID, actorRole)
	if err != nil {
		respondActivationError(c, err, "Gagal membuat tautan aktivasi")
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "GENERATE_ACTIVATION_LINK",
		Entity:    "user",
		EntityID:  result.UserID,
		Details:   fmt.Sprintf("Membuat tautan aktivasi untuk pengguna '%s' (%s)", result.Name, result.Role),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, result, "Tautan aktivasi berhasil dibuat")
}

/* POST /api/admin/users/activation-links (Admin & Operator) */
func (h *UserHandler) BulkGenerateActivationLinks(c *gin.Context) {
	var input BulkActivationLinksInput
	if err := c.ShouldBindJSON(&input); err != nil {
		// Izinkan body kosong untuk men-generate semua user non-admin yang belum aktif
		input = BulkActivationLinksInput{}
	}

	actorID, actorRole := getActorContext(c)
	result, err := h.Activation.BulkGenerate(c.Request.Context(), input.IDs, input.IDBatch, actorID, actorRole)
	if err != nil {
		respondActivationError(c, err, "Gagal membuat tautan aktivasi secara massal")
		return
	}

	if result.GeneratedCount == 0 {
		response.JSONError(c, http.StatusBadRequest, "Tidak ada pengguna non-admin yang belum aktif untuk dibuatkan tautan aktivasi", gin.H{
			"generated_count": 0,
			"skipped_count":   result.SkippedCount,
		})
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "BULK_GENERATE_ACTIVATION_LINK",
		Entity:    "user",
		Details:   fmt.Sprintf("Membuat %d tautan aktivasi secara massal (%d dilewati)", result.GeneratedCount, result.SkippedCount),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, result, fmt.Sprintf("%d tautan aktivasi berhasil dibuat", result.GeneratedCount))
}
