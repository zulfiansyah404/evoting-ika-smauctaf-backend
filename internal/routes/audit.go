package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// AuditRoutes mendaftarkan endpoint untuk riwayat audit trail (khusus Admin)
func AuditRoutes(admin *gin.RouterGroup, h *handlers.AuditHandler) {
	admin.GET("/audit-logs", h.GetAuditLogs)
}
