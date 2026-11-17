package handlers

import (
	"log"
	"net/http"
	"strconv"

	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuditHandler struct {
	Service *services.AuditService
}

func NewAuditHandler(db *gorm.DB) *AuditHandler {
	return &AuditHandler{
		Service: services.NewAuditService(db),
	}
}

// GetAuditLogs mengembalikan riwayat audit log dengan filter dan pagination
func (h *AuditHandler) GetAuditLogs(c *gin.Context) {
	entity := c.Query("entity")
	action := c.Query("action")
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	logs, total, err := h.Service.GetAuditLogs(c.Request.Context(), entity, action, search, page, limit)
	if err != nil {
		log.Printf("[ERROR] Gagal mengambil data audit log: %v", err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat mengambil data log audit", nil)
		return
	}

	response.JSONSuccess(c, gin.H{
		"items": logs,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	}, "Audit logs berhasil diambil")
}
