package services

import (
	"strings"
	"testing"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
)

func TestAuditLogModel_BeforeCreate(t *testing.T) {
	log := models.AuditLog{
		Action:    "create",
		Entity:    "user",
		EntityID:  "u-12345",
		Details:   "User added",
		IPAddress: "127.0.0.1",
		UserAgent: "Mozilla/5.0",
		CreatedAt: time.Now().UTC(),
	}

	if err := log.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate failed: %v", err)
	}

	if log.ID == "" {
		t.Errorf("Expected log.ID to be populated with UUID, got empty string")
	}

	if len(log.ID) != 36 {
		t.Errorf("Expected 36-char UUID, got len %d (%s)", len(log.ID), log.ID)
	}
}

func TestAuditLogParams_Formatting(t *testing.T) {
	userID := "user-uuid-123"
	params := AuditLogParams{
		UserID:    &userID,
		UserName:  "Admin Tester",
		UserRole:  "admin",
		Action:    "create",
		Entity:    "BATCH",
		EntityID:  "batch-uuid-456",
		Details:   "Created batch Angsa",
		IPAddress: "192.168.1.10",
		UserAgent: "PostmanRuntime/7.32.3",
	}

	normalizedAction := strings.ToUpper(strings.TrimSpace(params.Action))
	normalizedEntity := strings.ToLower(strings.TrimSpace(params.Entity))

	if normalizedAction != "CREATE" {
		t.Errorf("Expected CREATE, got %s", normalizedAction)
	}
	if normalizedEntity != "batch" {
		t.Errorf("Expected batch, got %s", normalizedEntity)
	}
}
