package routes

import (
	"time"

	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func BallotRoutes(api *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.BallotHandler, rdb *redis.Client) {
	// Dilindungi autentikasi dan Rate Limiter per User (max 5 request per menit)
	api.POST("/ballots", middleware.RequireAuth(), middleware.RateLimiterByUser(rdb, 5, time.Minute, "ballot"), h.CastBallot)
	api.GET("/me/voted-elections", middleware.RequireAuth(), h.GetMyVotedElections)
	api.GET("/elections/:id/results", h.GetResults)
	admin.GET("/ballots", h.GetBallots)
	admin.GET("/elections/:id/results", h.GetAdminResults)
}
