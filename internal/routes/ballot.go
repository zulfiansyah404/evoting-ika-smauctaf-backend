package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func BallotRoutes(api *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.BallotHandler) {
	api.POST("/ballots", middleware.RequireAuth(), h.CastBallot)
	admin.GET("/ballots", h.GetBallots)
}