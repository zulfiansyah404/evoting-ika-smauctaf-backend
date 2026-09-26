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
	// global recovery middleware that returns standardized responses
	r.Use(middleware.Recovery())

	// 1. Inisialisasi semua Handlers
	userHandler := handlers.NewUserHandler(db)
	candidateHandler := handlers.NewCandidateHandler(db)
	electionHandler := handlers.NewElectionHandler(db)
	batchHandler := handlers.NewBatchHandler(db)
	ballotHandler := handlers.NewBallotHandler(db, rdb)
	auditHandler := handlers.NewAuditHandler(db)

	// 2. Buat Base Grouping
	api := r.Group("/api")

	// Grup Admin (dengan middleware)
	admin := api.Group("/admin")
	admin.Use(middleware.RequireAdmin())

	// 3. Panggil dan daftarkan rute dari masing-masing file
	UserRoutes(api, admin, userHandler)
	CandidateRoutes(api, admin, candidateHandler)
	ElectionRoutes(api, admin, electionHandler)
	BatchRoutes(api, admin, batchHandler)
	BallotRoutes(api, admin, ballotHandler)
	AuditRoutes(admin, auditHandler)
	return r
}
