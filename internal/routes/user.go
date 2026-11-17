package routes

import (
	"time"

	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func UserRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.UserHandler, rdb *redis.Client) {
	// Rute Publik (Dilindungi Rate Limiter: max 5 percobaan per menit per IP)
	public.POST("/login", middleware.RateLimiter(rdb, 5, time.Minute, "login"), h.Login)

	// Rute Terautentikasi (Voter / Semua Pengguna)
	public.PUT("/me/password", middleware.RequireAuth(), middleware.RateLimiterByUser(rdb, 5, time.Minute, "change_password"), h.ChangePassword)

	// Rute Admin
	admin.GET("/users", h.GetUsers)
	admin.POST("/user", h.AddUser)
	admin.POST("/users", h.AddMultipleUsers)
	admin.PUT("/user/:id", h.UpdateUser)
	admin.DELETE("/user/:id", h.DeleteUser)
	admin.POST("/users/bulk-delete", h.BulkDeleteUsers)
}
