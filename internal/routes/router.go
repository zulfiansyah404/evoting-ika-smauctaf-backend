package routes

import (
	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SetupRouter adalah titik masuk untuk konfigurasi semua rute
func SetupRouter(db *gorm.DB, rdb *redis.Client) *gin.Engine {
	r := gin.Default()

	// 1. Inisialisasi semua Handlers
	userHandler := handlers.NewUserHandler(db)
	
	// 2. Buat Base Grouping
	api := r.Group("/api")
	
	// Grup Admin (dengan middleware)
	admin := api.Group("/admin")
	admin.Use(middleware.RequireAdmin())

	// 3. Panggil dan daftarkan rute dari masing-masing file
	UserRoutes(api, admin, userHandler)

	return r
}