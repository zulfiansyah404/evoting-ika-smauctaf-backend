package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secretKey := "test-secret-key-32-bytes-long-12345"
	os.Setenv("JWT_SECRET", secretKey)
	defer os.Unsetenv("JWT_SECRET")

	generateToken := func(method jwt.SigningMethod, claims jwt.MapClaims, key interface{}) string {
		token := jwt.NewWithClaims(method, claims)
		str, err := token.SignedString(key)
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}
		return str
	}

	t.Run("Valid HS256 Token should pass RequireAuth and set context", func(t *testing.T) {
		token := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-uuid-123",
			"role":    "admin",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(secretKey))

		r := gin.New()
		r.GET("/protected", RequireAuth(), func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			role, _ := c.Get("role")
			c.JSON(http.StatusOK, gin.H{"user_id": userID, "role": role})
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	t.Run("Algorithm Confusion: None Algorithm (alg=none) should be rejected", func(t *testing.T) {
		token := generateToken(jwt.SigningMethodNone, jwt.MapClaims{
			"user_id": "attacker-id",
			"role":    "admin",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, jwt.UnsafeAllowNoneSignatureType)

		r := gin.New()
		r.GET("/protected", RequireAuth(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized for none algorithm, got %d", w.Code)
		}
	})

	t.Run("Algorithm Confusion: RSA (RS256) signature should be rejected by HMAC validator", func(t *testing.T) {
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("failed to generate RSA key: %v", err)
		}

		token := generateToken(jwt.SigningMethodRS256, jwt.MapClaims{
			"user_id": "attacker-id",
			"role":    "admin",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, privateKey)

		r := gin.New()
		r.GET("/protected", RequireAuth(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized for RSA algorithm, got %d", w.Code)
		}
	})

	t.Run("Expired Token should be rejected", func(t *testing.T) {
		token := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-uuid-123",
			"role":    "voter",
			"exp":     time.Now().Add(-time.Hour).Unix(),
		}, []byte(secretKey))

		r := gin.New()
		r.GET("/protected", RequireAuth(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized for expired token, got %d", w.Code)
		}
	})

	t.Run("Empty JWT_SECRET should reject all tokens", func(t *testing.T) {
		os.Setenv("JWT_SECRET", "")
		defer os.Setenv("JWT_SECRET", secretKey)

		token := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "user-uuid-123",
			"role":    "admin",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(""))

		r := gin.New()
		r.GET("/protected", RequireAuth(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized when JWT_SECRET is empty, got %d", w.Code)
		}
	})

	t.Run("RequireAdmin role checking", func(t *testing.T) {
		r := gin.New()
		r.GET("/admin-only", RequireAdmin(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		adminToken := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "admin-1",
			"role":    "admin",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(secretKey))

		voterToken := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "voter-1",
			"role":    "voter",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(secretKey))

		// Admin should pass (200)
		req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("admin expected 200, got %d", w.Code)
		}

		// Voter should be forbidden (403)
		req2 := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
		req2.Header.Set("Authorization", "Bearer "+voterToken)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusForbidden {
			t.Errorf("voter expected 403, got %d", w2.Code)
		}
	})

	t.Run("RequireAdminOrOperator role checking", func(t *testing.T) {
		r := gin.New()
		r.GET("/operator-or-admin", RequireAdminOrOperator(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		operatorToken := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "operator-1",
			"role":    "operator",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(secretKey))

		voterToken := generateToken(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "voter-1",
			"role":    "voter",
			"exp":     time.Now().Add(time.Hour).Unix(),
		}, []byte(secretKey))

		// Operator should pass (200)
		req := httptest.NewRequest(http.MethodGet, "/operator-or-admin", nil)
		req.Header.Set("Authorization", "Bearer "+operatorToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("operator expected 200, got %d", w.Code)
		}

		// Voter should be forbidden (403)
		req2 := httptest.NewRequest(http.MethodGet, "/operator-or-admin", nil)
		req2.Header.Set("Authorization", "Bearer "+voterToken)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusForbidden {
			t.Errorf("voter expected 403, got %d", w2.Code)
		}
	})
}
