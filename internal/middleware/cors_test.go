package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware())
	r.GET("/api/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	return r
}

func TestCORSMiddleware_AllowedOrigin(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://example.com")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	r := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://localhost:3000" {
		t.Errorf("expected Access-Control-Allow-Origin 'http://localhost:3000', got '%s'", allowOrigin)
	}

	allowCreds := w.Header().Get("Access-Control-Allow-Credentials")
	if allowCreds != "true" {
		t.Errorf("expected Access-Control-Allow-Credentials 'true', got '%s'", allowCreds)
	}
}

func TestCORSMiddleware_DisallowedOrigin(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	r := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/ping", nil)
	req.Header.Set("Origin", "http://malicious-site.com")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "" {
		t.Errorf("expected empty Access-Control-Allow-Origin, got '%s'", allowOrigin)
	}
}

func TestCORSMiddleware_PreflightOptions(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	r := setupTestRouter()

	req, _ := http.NewRequest(http.MethodOptions, "/api/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204 for OPTIONS preflight, got %d", w.Code)
	}

	allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "http://localhost:3000" {
		t.Errorf("expected Access-Control-Allow-Origin 'http://localhost:3000', got '%s'", allowOrigin)
	}

	allowMethods := w.Header().Get("Access-Control-Allow-Methods")
	if allowMethods == "" {
		t.Error("expected Access-Control-Allow-Methods header to be set")
	}
}

func TestCORSMiddleware_WildcardOrigin(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "*")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	r := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/ping", nil)
	req.Header.Set("Origin", "http://any-domain.com")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "*" {
		t.Errorf("expected Access-Control-Allow-Origin '*', got '%s'", allowOrigin)
	}

	allowCreds := w.Header().Get("Access-Control-Allow-Credentials")
	if allowCreds != "" {
		t.Errorf("expected empty Access-Control-Allow-Credentials with wildcard origin, got '%s'", allowCreds)
	}
}

func TestCORSMiddleware_EmptyEnvDeniesOrigin(t *testing.T) {
	os.Unsetenv("CORS_ALLOWED_ORIGINS")

	r := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/ping", nil)
	req.Header.Set("Origin", "http://any-domain.com")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	if allowOrigin := w.Header().Get("Access-Control-Allow-Origin"); allowOrigin != "" {
		t.Errorf("expected empty Access-Control-Allow-Origin when env is unset, got '%s'", allowOrigin)
	}
	if allowCreds := w.Header().Get("Access-Control-Allow-Credentials"); allowCreds != "" {
		t.Errorf("expected empty Access-Control-Allow-Credentials when env is unset, got '%s'", allowCreds)
	}
}
