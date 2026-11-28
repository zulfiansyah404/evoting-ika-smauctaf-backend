package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestUser_PasswordHashNotSerializedToJSON(t *testing.T) {
	plainPassword := "secretPassword123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	email := "voter@example.com"
	number := "081234567890"
	user := User{
		ID:           "test-uuid-1234",
		Name:         "Budi Santoso",
		Email:        &email,
		Number:       &number,
		PasswordHash: string(hashedPassword),
		Role:         "voter",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	bytes, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("failed to marshal user to JSON: %v", err)
	}

	jsonStr := string(bytes)

	// Ensure raw hash is not exposed
	if strings.Contains(jsonStr, string(hashedPassword)) {
		t.Errorf("SECURITY RISK: User JSON contains raw password hash string: %s", jsonStr)
	}

	// Ensure neither "password" nor "PasswordHash" keys are present
	var jsonMap map[string]interface{}
	if err := json.Unmarshal(bytes, &jsonMap); err != nil {
		t.Fatalf("failed to unmarshal generated JSON: %v", err)
	}

	if _, exists := jsonMap["password"]; exists {
		t.Errorf("SECURITY RISK: User JSON contains 'password' key: %s", jsonStr)
	}
	if _, exists := jsonMap["password_hash"]; exists {
		t.Errorf("SECURITY RISK: User JSON contains 'password_hash' key: %s", jsonStr)
	}
	if _, exists := jsonMap["PasswordHash"]; exists {
		t.Errorf("SECURITY RISK: User JSON contains 'PasswordHash' key: %s", jsonStr)
	}
}

func TestUser_CheckPassword(t *testing.T) {
	plainPassword := "mySecurePass@123"
	hashed, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := User{
		PasswordHash: string(hashed),
	}

	if !user.CheckPassword(plainPassword) {
		t.Errorf("expected CheckPassword to return true for correct password")
	}

	if user.CheckPassword("wrongPassword") {
		t.Errorf("expected CheckPassword to return false for wrong password")
	}

	pendingUser := User{
		PasswordHash: "",
		ActivatedAt:  nil,
	}
	if pendingUser.CheckPassword("") || pendingUser.CheckPassword("anything") {
		t.Errorf("expected CheckPassword to return false for unactivated user with empty password hash")
	}
	if pendingUser.IsActivated() {
		t.Errorf("expected IsActivated to return false when ActivatedAt is nil")
	}
}
