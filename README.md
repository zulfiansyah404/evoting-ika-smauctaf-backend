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

## 🚀 Menjalankan Project

### 1. Prasyarat
- Go 1.25 atau lebih baru
- PostgreSQL Server
- Redis Server

### 2. Konfigurasi
Salin file `.env.example` ke `.env` dan sesuaikan kredensial:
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