package routes

import (
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestSetupRouter_NoPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("SetupRouter panicked: %v", r)
		}
	}()

	// Inisialisasi router dengan pointer nil untuk DB dan Redis
	// karena registrasi route Gin hanya memeriksa string path & handler signature
	r := SetupRouter(&gorm.DB{}, nil)
	if r == nil {
		t.Fatal("expected gin.Engine instance, got nil")
	}

	routes := r.Routes()
	if len(routes) == 0 {
		t.Fatal("expected registered routes, got 0")
	}
}
