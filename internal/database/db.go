package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	godotenv.Load()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))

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
		&models.Election{},
		&models.Candidate{},
		&models.Ballot{},
		&models.VoterLog{},
		&models.AuditLog{},
	)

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
		admin = models.User{
			ID:           uuid.NewString(),
			Name:         "Administrator",
			Email:        &adminEmail,
			PasswordHash: os.Getenv("PASSWORD_ADMIN"),
			Role:         "admin",
		}
		db.Create(&admin)
		log.Println("Admin default dibuat")
	}

	return db
}
