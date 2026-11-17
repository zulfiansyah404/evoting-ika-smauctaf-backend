package routes

import (
	"log"
	"os"
	"strings"

	"evoting-ika-smauctaf-backend/internal/handlers"
	"evoting-ika-smauctaf-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SetupRouter adalah titik masuk untuk konfigurasi semua rute
func SetupRouter(db *gorm.DB, rdb *redis.Client) *gin.Engine {
	r := gin.Default()
	configureTrustedProxies(r)
	// global recovery middleware that returns standardized responses
	r.Use(middleware.Recovery())
	// global CORS middleware
	r.Use(middleware.CORSMiddleware())

	// 1. Inisialisasi semua Handlers
	userHandler := handlers.NewUserHandler(db)
	candidateHandler := handlers.NewCandidateHandler(db, rdb)
	electionHandler := handlers.NewElectionHandler(db, rdb)
	questionHandler := handlers.NewQuestionHandler(db, rdb)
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
	UserRoutes(api, adminOperator, userHandler, rdb)
	BatchRoutes(api, adminOperator, adminStrict, batchHandler)
	CandidateRoutes(api, adminStrict, candidateHandler)
	ElectionRoutes(api, adminStrict, electionHandler)
	QuestionRoutes(api, adminStrict, questionHandler)
	FeedbackRoutes(adminStrict, feedbackHandler)
	BallotRoutes(api, adminStrict, ballotHandler, rdb)
	AuditRoutes(adminStrict, auditHandler)
	return r
}

func configureTrustedProxies(r *gin.Engine) {
	raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES"))
	if raw == "" {
		if err := r.SetTrustedProxies(nil); err != nil {
			log.Printf("[WARN] Gagal mengatur trusted proxies ke nil: %v", err)
		}
		return
	}

	var proxies []string
	for _, p := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			proxies = append(proxies, trimmed)
		}
	}
	if err := r.SetTrustedProxies(proxies); err != nil {
		log.Printf("[WARN] Gagal mengatur TRUSTED_PROXIES (%v): %v", proxies, err)
		_ = r.SetTrustedProxies(nil)
	}
}
