package database

import (
	"log"
	"os"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/config"
	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	godotenv.Load()

	dsn, err := config.BuildPostgresDSN()
	if err != nil {
		log.Fatalf("Konfigurasi database tidak valid: %v", err)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(80)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	err = db.AutoMigrate(
		&models.Batch{},
		&models.User{},
		&models.UserActivationToken{},
		&models.Election{},
		&models.Question{},
		&models.Candidate{},
		&models.Feedback{},
		&models.Ballot{},
		&models.VoterLog{},
		&models.AuditLog{},
	)

	// Penyesuaian constraint skema fleksibel jika database sudah ada sebelumnya
	_ = db.Exec("ALTER TABLE candidates ALTER COLUMN id_user DROP NOT NULL;").Error
	_ = db.Exec("DROP INDEX IF EXISTS idx_election_user;").Error
	_ = db.Exec("ALTER TABLE elections DROP CONSTRAINT IF EXISTS uni_elections_name;").Error
	// Backfill idempoten: user lama yang sudah memiliki password_hash dianggap sudah aktif
	_ = db.Exec("UPDATE users SET activated_at = created_at WHERE activated_at IS NULL AND password_hash <> '';").Error

	// Migrasi data lama: Pastikan setiap election memiliki minimal satu question default
	var existingElections []models.Election
	if err := db.Find(&existingElections).Error; err == nil {
		for _, el := range existingElections {
			var qCount int64
			db.Model(&models.Question{}).Where("id_election = ?", el.ID).Count(&qCount)
			if qCount == 0 {
				qTitle := el.Question
				if strings.TrimSpace(qTitle) == "" {
					qTitle = el.Name
				}
				defaultQ := models.Question{
					ID:          uuid.NewString(),
					IDElection:  el.ID,
					Title:       qTitle,
					Description: el.Description,
					OrderNumber: 1,
					IsRequired:  true,
				}
				if err := db.Create(&defaultQ).Error; err == nil {
					_ = db.Model(&models.Candidate{}).
						Where("id_election = ? AND (id_question IS NULL OR id_question = '')", el.ID).
						Update("id_question", defaultQ.ID).Error
					_ = db.Model(&models.Ballot{}).
						Where("election_id = ? AND (question_id IS NULL OR question_id = '')", el.ID).
						Update("question_id", defaultQ.ID).Error
				}
			}
		}
	}

	if err != nil {
		log.Printf("Peringatan Migrate: %v", err)
	}

	if err := seedBatchesIfEmpty(db); err != nil {
		log.Printf("Peringatan seed batch: %v", err)
	}

	if err := seedUsersIfEmpty(db); err != nil {
		log.Printf("Peringatan seed user: %v", err)
	}

	// Seeding admin otomatis
	var admin models.User
	adminEmail := os.Getenv("EMAIL_ADMIN")
	if adminEmail == "" {
		adminEmail = "admin@smauctaf.sch.id"
	}
	if err := db.Where("email = ?", adminEmail).First(&admin).Error; err != nil {
		adminPassword := os.Getenv("PASSWORD_ADMIN")
		if err := config.ValidateAdminPassword(adminPassword); err != nil {
			log.Fatalf("[FATAL KEAMANAN] Gagal membuat admin default: %v", err)
		}
		now := time.Now().UTC()
		admin = models.User{
			ID:           uuid.NewString(),
			Name:         "Administrator",
			Email:        &adminEmail,
			PasswordHash: adminPassword,
			Role:         "admin",
			ActivatedAt:  &now,
		}
		if err := db.Create(&admin).Error; err != nil {
			log.Fatalf("Gagal membuat admin default: %v", err)
		}
		log.Println("Admin default dibuat")
	}

	return db
}
