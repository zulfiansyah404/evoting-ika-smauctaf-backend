# AI Agent Guidelines - E-Voting IKA SMAUCTAF Backend

Dokumen ini berisi konteks arsitektur, panduan teknis, dan aturan konvensi untuk AI Coding Assistant saat mengembangkan kode di repositori ini.

---

## 1. Ringkasan Proyek & Tech Stack
Backend REST API dan Background Worker untuk sistem pemilihan online Ikatan Alumni SMA Unggulan CT Foundation (IKA SMAUCTAF).

- **Bahasa**: Go 1.25+
- **HTTP Framework**: [Gin Gonic](https://github.com/gin-gonic/gin)
- **Database & ORM**: PostgreSQL via [GORM](https://gorm.io/)
- **Cache & Message Queue**: Redis (menggunakan Redis List/Stream untuk antrean ballot)
- **Keamanan**: JWT Authentication & HMAC-SHA256 Anonymous Ballot Signature

---

## 2. Struktur Proyek & Alur Data
Proyek ini mengadopsi arsitektur modular berlapisan (*layered architecture*):

```
├── cmd/
│   ├── api/            # Entrypoint utama HTTP REST API Server
│   └── worker/         # Entrypoint Background Worker (konsumsi queue ballot Redis)
├── internal/
│   ├── database/       # Inisialisasi DB (PostgreSQL) & Redis Client
│   ├── handlers/       # HTTP controller: parse request & panggil service
│   ├── middleware/     # Auth JWT, Role check, Recovery, CORS
│   ├── models/         # GORM database models & struct entitas
│   ├── response/       # Format respons JSON standar (JSONSuccess, JSONError, dll)
│   ├── routes/         # Definisi router Gin dan registrasi endpoint
│   └── services/       # Core business logic, operasi DB, enkripsi, dan hashing
├── seeds/              # Skrip inisialisasi / seeding data awal
├── docs/               # Dokumentasi API tambahan
└── Jenkinsfile         # CI/CD pipeline definition
```

### Alur Eksekusi Request:
`Client Request` $\rightarrow$ `Middleware (Auth/Role)` $\rightarrow$ `Routes` $\rightarrow$ `Handlers (Binding/Validation)` $\rightarrow$ `Services (Business Logic/DB/Queue)` $\rightarrow$ `Response (internal/response)`

---

## 3. Konvensi Kode & Standar Pengembangan

### A. Format Response HTTP
Selalu gunakan helper seragam dari package `internal/response`:
- Berhasil (200 OK): `response.JSONSuccess(c, data, "pesan sukses")`
- Berhasil Dibuat (201 Created): `response.JSONCreated(c, data, "pesan berhasil dibuat")`
- Error / Validasi: `response.JSONError(c, httpStatusCode, "pesan error", errorDetails)`
*Dilarang* membuat format JSON respons manual seperti `c.JSON(200, gin.H{...})` di handlers baru.

### B. Error Handling & Logging
- Jangan pernah mengabaikan return `error` (hindari `_ = err`).
- Tangani error sedini mungkin (*fail fast*).
- Gunakan error wrapping atau log konteks error yang jelas pada layer `services/`.

### C. Keamanan & Anonimitas Ballot
- Fitur voting menerapkan anonimitas pemilih (*secret ballot*).
- Pemilih diverifikasi hak suaranya, namun surat suara (*ballot*) ditandatangani menggunakan HMAC-SHA256 (`BALLOT_HMAC_SECRET`) dan diproses asinkron via Redis Worker agar identitas pemilih tidak dapat direlasikan langsung dengan pilihan kandidat.
- **PENTING**: Jangan pernah mengubah atau merusak mekanisme HMAC signature dan pemisahan data ballot tanpa instruksi eksplisit.
- Jangan pernah menuliskan secret key, password, token, atau credential apa pun secara hardcoded di kode. Ambil selalu dari environment variable via `os.Getenv()`.

### D. Operasi Database & Transaksi
- Untuk operasi yang melibatkan beberapa write/update secara berurutan (misal: memvalidasi status vote user dan mengurangi kuota/merekam log), gunakan database transaction (`tx := db.Begin()`) dan pastikan `tx.Rollback()` serta `tx.Commit()` ditangani dengan benar.

---

## 4. Perintah Operasional Penting

| Perintah | Deskripsi |
| :--- | :--- |
| `go run ./cmd/api` | Menjalankan REST API server |
| `go run ./cmd/worker` | Menjalankan background ballot consumer worker |
| `go test -v ./...` | Menjalankan seluruh test suite |
| `go test -v ./internal/services -run <NamaTest>` | Menjalankan unit test tertentu |
| `go vet ./...` | Menjalankan static code analysis bawaan Go |
| `go mod download && go mod verify` | Verifikasi integritas dependency |

---

## 5. Instruksi Khusus untuk AI Agent Saat Melakukan Task
1. **Langkah Penambahan Endpoint Baru**:
   - Tentukan struct model/payload di `internal/models/` jika ada tabel/relasi baru.
   - Implementasikan logika bisnis di `internal/services/`.
   - Buat handler di `internal/handlers/` dengan binding validasi request dan response standard.
   - Daftarkan route di `internal/routes/` lengkap dengan middleware proteksi yang relevan.
2. **Verifikasi Otomatis**:
   - Setelah membuat atau mengubah file `.go`, jalankan `go vet ./...` dan `go test -v ./...` untuk memastikan tidak ada kesalahan kompilasi, tipe data, atau regresi logika.
3. **Dokumentasi**:
   - Jika mengubah kontrak API request/response, perbarui juga dokumentasi endpoint di `docs/` atau file dokumentasi terkait.
