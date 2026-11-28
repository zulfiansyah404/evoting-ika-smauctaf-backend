# E-Voting IKA SMAUCTAF Backend

Backend REST API untuk sistem pemilihan umum online Ikatan Alumni SMA Unggulan CT Foundation (IKA SMAUCTAF).

---

## 🛠️ Tech Stack
- **Language**: Go 1.25+
- **Framework**: Gin Gonic
- **ORM & Database**: GORM + PostgreSQL
- **Queue & Cache**: Redis
- **Security**: JWT Authentication & HMAC-SHA256 Anonymous Ballot Signature

---

## 📖 Dokumentasi API
Dokumentasi lengkap mengenai seluruh endpoint, format request/response, dan autentikasi dapat dibaca di:
👉 **[API_DOCUMENTATION.md](API_DOCUMENTATION.md)**

---

## 🐳 Menjalankan dengan Docker (Direkomendasikan)

### 1. Prasyarat
- Docker Engine & Docker Compose v2

### 2. Konfigurasi
Salin file `.env.example` ke `.env` dan sesuaikan kredensial (`JWT_SECRET`, `BALLOT_SECRET`, `PASSWORD_ADMIN`, dll):
```bash
cp .env.example .env
```

### 3. Build & Jalankan Semua Service
Perintah ini akan menjalankan PostgreSQL, Redis, REST API (`:8080`), dan Background Worker sekaligus:
```bash
docker compose up -d --build
```

Perintah operasional lainnya:
```bash
# Lihat status container
docker compose ps

# Lihat log API & Worker secara realtime
docker compose logs -f api worker

# Hentikan semua container
docker compose down

# Hentikan semua container dan hapus volume database & redis (reset data)
docker compose down -v
```

---

## 🚀 Menjalankan Tanpa Docker (Manual)

### 1. Prasyarat
- Go 1.25 atau lebih baru
- PostgreSQL Server
- Redis Server

### 2. Konfigurasi
Salin file `.env.example` ke `.env` dan sesuaikan kredensial (gunakan `DB_HOST=localhost` dan `REDIS_HOST=localhost:6379`):
```bash
cp .env.example .env
```

### 3. Menjalankan REST API & Background Worker
Jalankan REST API Server:
```bash
go run ./cmd/api
```

Jalankan Background Ballot Queue Worker di terminal terpisah:
```bash
go run ./cmd/worker
```