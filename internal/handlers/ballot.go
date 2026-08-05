package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BallotHandler struct {
	DB *gorm.DB
}

func NewBallotHandler(db *gorm.DB) *BallotHandler {
	return &BallotHandler{DB: db}
}

/* Function 1: Cast a Ballot */
func (h *BallotHandler) CastBallot(c *gin.Context) {
	
}