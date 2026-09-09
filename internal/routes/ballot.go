package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func BallotRoutes(api *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.BallotHandler) {
	api.POST("/ballots", middleware.RequireAuth(), h.CastBallot)
	api.GET("/elections/:election_id/results", h.GetResults)
	admin.GET("/ballots", h.GetBallots)
}
