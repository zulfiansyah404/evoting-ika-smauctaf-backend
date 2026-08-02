package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// UserRoutes mendaftarkan rute publik dan admin untuk entitas User
func UserRoutes(public *gin.RouterGroup, admin *gin.RouterGroup, h *handlers.UserHandler) {
	// Rute Publik
	public.POST("/login", h.Login)

	// Rute Admin
	admin.GET("/users", h.GetUsers)
	admin.POST("/users", h.AddUser)
	admin.PUT("/users/:id", h.UpdateUser)
	admin.DELETE("/users/:id", h.DeleteUser)
}
