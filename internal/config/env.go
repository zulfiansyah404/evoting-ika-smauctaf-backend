package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// MinSecretLength adalah panjang minimum karakter yang dibutuhkan untuk secret cryptographic (HMAC-SHA256)
const MinSecretLength = 32

// MinAdminPasswordLength adalah panjang minimum karakter untuk PASSWORD_ADMIN default
const MinAdminPasswordLength = 12

var (
	ErrJWTSecretTooShort    = fmt.Errorf("JWT_SECRET wajib diisi dan memiliki panjang minimal %d karakter", MinSecretLength)
	ErrBallotSecretTooShort = fmt.Errorf("BALLOT_SECRET wajib diisi dan memiliki panjang minimal %d karakter", MinSecretLength)
)

// ValidateAPISecrets memvalidasi variabel rahasia yang dibutuhkan oleh REST API (JWT_SECRET & BALLOT_SECRET)
func ValidateAPISecrets() error {
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < MinSecretLength {
		return ErrJWTSecretTooShort
	}

	ballotSecret := os.Getenv("BALLOT_SECRET")
	if len(ballotSecret) < MinSecretLength {
		return ErrBallotSecretTooShort
	}

	return nil
}

// GetDBSSLMode mengembalikan mode SSL PostgreSQL dari env DB_SSLMODE (default: require).
func GetDBSSLMode() (string, error) {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("DB_SSLMODE")))
	if mode == "" {
		return "require", nil
	}
	switch mode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return mode, nil
	default:
		return "", fmt.Errorf("DB_SSLMODE tidak valid: %q", mode)
	}
}

// BuildPostgresDSN menyusun DSN PostgreSQL dengan konfigurasi SSL yang aman.
func BuildPostgresDSN() (string, error) {
	sslMode, err := GetDBSSLMode()
	if err != nil {
		return "", err
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"), sslMode)

	if rootCert := strings.TrimSpace(os.Getenv("DB_SSLROOTCERT")); rootCert != "" {
		dsn += fmt.Sprintf(" sslrootcert=%s", rootCert)
	}
	return dsn, nil
}

// ValidateAdminPassword memastikan PASSWORD_ADMIN memenuhi syarat panjang dan kompleksitas minimum.
func ValidateAdminPassword(password string) error {
	trimmed := strings.TrimSpace(password)
	if len(trimmed) < MinAdminPasswordLength {
		return fmt.Errorf("PASSWORD_ADMIN wajib diisi dan minimal %d karakter", MinAdminPasswordLength)
	}

	weakPasswords := map[string]bool{
		"admin123":     true,
		"admin123456":  true,
		"password":     true,
		"password123":  true,
		"123456789012": true,
		"qwerty123456": true,
	}
	if weakPasswords[strings.ToLower(trimmed)] {
		return fmt.Errorf("PASSWORD_ADMIN menggunakan kata sandi default/lemah yang tidak diizinkan")
	}

	var hasUpper, hasLower, hasDigitOrSymbol bool
	for _, r := range trimmed {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r) || unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasDigitOrSymbol = true
		}
	}

	if !hasUpper || !hasLower || !hasDigitOrSymbol {
		return fmt.Errorf("PASSWORD_ADMIN harus mengandung kombinasi huruf besar, huruf kecil, dan angka/simbol")
	}

	return nil
}

// ValidateWorkerSecrets memvalidasi variabel rahasia yang dibutuhkan oleh background Ballot Worker (BALLOT_SECRET)
func ValidateWorkerSecrets() error {
	ballotSecret := os.Getenv("BALLOT_SECRET")
	if len(ballotSecret) < MinSecretLength {
		return ErrBallotSecretTooShort
	}

	return nil
}

// GetFrontendBaseURL mengembalikan base URL frontend untuk menyusun link aktivasi akun.
func GetFrontendBaseURL() string {
	base := strings.TrimSpace(os.Getenv("FRONTEND_BASE_URL"))
	if base == "" {
		return "http://localhost:3000"
	}
	return strings.TrimRight(base, "/")
}

// GetActivationTokenTTL mengembalikan masa berlaku token aktivasi (default: 72 jam).
func GetActivationTokenTTL() time.Duration {
	raw := strings.TrimSpace(os.Getenv("ACTIVATION_TOKEN_TTL_HOURS"))
	if raw == "" {
		return 72 * time.Hour
	}
	hours, err := strconv.Atoi(raw)
	if err != nil || hours <= 0 {
		return 72 * time.Hour
	}
	return time.Duration(hours) * time.Hour
}
