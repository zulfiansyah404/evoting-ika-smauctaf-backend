package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.UserHandler) {
	// Rute Publik
	public.POST("/login", h.Login)

	// Rute Admin
	admin.GET("/users", h.GetUsers)
	admin.POST("/user", h.AddUser)
	admin.POST("/users", h.AddMultipleUsers)
	admin.PUT("/user/:id", h.UpdateUser)
	admin.DELETE("/user/:id", h.DeleteUser)
	admin.POST("/users/bulk-delete", h.BulkDeleteUsers)
}
