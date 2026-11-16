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
	// global CORS middleware
	r.Use(middleware.CORSMiddleware())

	// 1. Inisialisasi semua Handlers
	userHandler := handlers.NewUserHandler(db)
	candidateHandler := handlers.NewCandidateHandler(db)
	electionHandler := handlers.NewElectionHandler(db)
	questionHandler := handlers.NewQuestionHandler(db)
	feedbackHandler := handlers.NewFeedbackHandler(db)
	batchHandler := handlers.NewBatchHandler(db)
	ballotHandler := handlers.NewBallotHandler(db, rdb)
	auditHandler := handlers.NewAuditHandler(db)

	// 2. Buat Base Grouping
	api := r.Group("/api")

	// Grup Khusus Admin (Akses Penuh)
	adminStrict := api.Group("/admin")
	adminStrict.Use(middleware.RequireAdmin())

	// Grup Bersama (Admin & Operator Voter)
	adminOperator := api.Group("/admin")
	adminOperator.Use(middleware.RequireAdminOrOperator())

	// 3. Panggil dan daftarkan rute dari masing-masing file
	UserRoutes(api, adminOperator, userHandler)
	BatchRoutes(api, adminOperator, adminStrict, batchHandler)
	CandidateRoutes(api, adminStrict, candidateHandler)
	ElectionRoutes(api, adminStrict, electionHandler)
	QuestionRoutes(api, adminStrict, questionHandler)
	FeedbackRoutes(adminStrict, feedbackHandler)
	BallotRoutes(api, adminStrict, ballotHandler)
	AuditRoutes(adminStrict, auditHandler)
	return r
}
