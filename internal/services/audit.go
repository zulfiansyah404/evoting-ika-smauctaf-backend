package services

import (
	"context"
	"log"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"

	"gorm.io/gorm"
)

type AuditService struct {
	DB *gorm.DB
}

func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{DB: db}
}

type AuditLogParams struct {
	UserID    *string
	UserName  string
	UserRole  string
	Action    string // "CREATE", "UPDATE", "DELETE", "LOGIN"
	Entity    string // "user", "batch", "election", "candidate", "auth"
	EntityID  string
	Details   string
	IPAddress string
	UserAgent string
}

// Log mencatat entri audit log secara asinkron (non-blocking) agar tidak memperlambat HTTP request
func (s *AuditService) Log(ctx context.Context, p AuditLogParams) {
	go func() {
		_ = s.LogSync(context.Background(), p)
	}()
}

// LogSync mencatat entri audit log secara sinkron (berguna saat test atau proses yang memerlukan konfirmasi langsung)
func (s *AuditService) LogSync(ctx context.Context, p AuditLogParams) error {
	entry := models.AuditLog{
		UserID:    p.UserID,
		UserName:  p.UserName,
		UserRole:  p.UserRole,
		Action:    strings.ToUpper(strings.TrimSpace(p.Action)),
		Entity:    strings.ToLower(strings.TrimSpace(p.Entity)),
		EntityID:  p.EntityID,
		Details:   p.Details,
		IPAddress: p.IPAddress,
		UserAgent: p.UserAgent,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.DB.WithContext(ctx).Create(&entry).Error; err != nil {
		log.Printf("Gagal mencatat audit log: %v", err)
		return err
	}
	return nil
}

// GetAuditLogs mengambil daftar riwayat audit dengan filter dan paginasi
func (s *AuditService) GetAuditLogs(ctx context.Context, entity, action, search string, page, limit int) ([]models.AuditLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var logs []models.AuditLog
	var total int64

	query := s.DB.WithContext(ctx).Model(&models.AuditLog{})

	if entity != "" {
		query = query.Where("entity = ?", strings.ToLower(entity))
	}
	if action != "" {
		query = query.Where("action = ?", strings.ToUpper(action))
	}
	if search != "" {
		term := "%" + search + "%"
		query = query.Where("user_name ILIKE ? OR details ILIKE ? OR entity_id ILIKE ? OR ip_address ILIKE ?", term, term, term, term)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
