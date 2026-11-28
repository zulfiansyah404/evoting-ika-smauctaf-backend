package routes

import (
	"time"

	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func UserRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.UserHandler, rdb *redis.Client) {
	// Rute Publik (Dilindungi Rate Limiter)
	public.POST("/login", middleware.RateLimiter(rdb, 5, time.Minute, "login"), h.Login)
	public.POST("/activate/validate", middleware.RateLimiter(rdb, 10, time.Minute, "activate_validate"), h.ValidateActivationToken)
	public.POST("/activate", middleware.RateLimiter(rdb, 10, time.Minute, "activate"), h.ActivateAccount)

	// Rute Terautentikasi (Voter / Semua Pengguna)
	public.PUT("/me/password", middleware.RequireAuth(), middleware.RateLimiterByUser(rdb, 5, time.Minute, "change_password"), h.ChangePassword)

	// Rute Admin & Operator
	admin.GET("/users", h.GetUsers)
	admin.POST("/user", h.AddUser)
	admin.POST("/users", h.AddMultipleUsers)
	admin.PUT("/user/:id", h.UpdateUser)
	admin.DELETE("/user/:id", h.DeleteUser)
	admin.POST("/users/bulk-delete", h.BulkDeleteUsers)
	admin.POST("/user/:id/activation-link", h.GenerateActivationLink)
	admin.POST("/users/activation-links", h.BulkGenerateActivationLinks)
}
