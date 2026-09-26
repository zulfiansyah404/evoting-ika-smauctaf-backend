# Technical Architecture & System Design - E-Voting Backend

**Repositori**: `evoting-ika-smauctaf-backend`  
**Cakupan**: REST API Server, PostgreSQL Database, Redis Queue Broker, dan Background Ballot Worker.

---

## 1. Tumpukan Teknologi (Tech Stack)

| Komponen | Teknologi | Keterangan |
| :--- | :--- | :--- |
| **Bahasa Pemrograman** | Go (Golang) 1.25+ | Berkecepatan tinggi, concurrency native via goroutines |
| **HTTP Web Framework** | [Gin Gonic](https://github.com/gin-gonic/gin) | Performa HTTP router minimalis dan efisien |
| **Database & ORM** | PostgreSQL 15+ & [GORM](https://gorm.io/) | RDBMS ACID compliant dengan auto-migration |
| **Queue & Cache** | Redis 7+ | Broker antrean surat suara via Redis List (`ballot:queue`) |
| **Autentikasi** | JWT (HS256) | Token bearer stateless (masa aktif 24 jam) |
| **Kriptografi** | HMAC-SHA256 & Bcrypt | Verifikasi signature ballot & hashing password |
| **CI/CD** | Jenkinsfile | Build binary mandiri (`bin/api` dan `bin/worker`) |

---

## 2. Pola Arsitektur Berlapis (Layered Architecture)

```
[ HTTP Request ]
       │
       ▼
[ internal/middleware ] ── (JWT Auth, Role RBAC, CORS, Recovery)
       │
       ▼
[ internal/routes ]     ── (Route mapping & grouping)
       │
       ▼
[ internal/handlers ]   ── (JSON binding, parameter validation, HTTP response)
       │
       ▼
[ internal/services ]   ── (Core business logic, HMAC sign, DB query, Redis push)
       │
   ┌───┴──────────┐
   ▼              ▼
[ PostgreSQL ]  [ Redis Queue ] ── (Asynchronous offload)
                      │
                      ▼
               [ cmd/worker ] ── (HMAC verify & insert to DB)
```

### Struktur Direktori:
- `cmd/api/main.go`: Entrypoint server HTTP Gin pada port `:8080`.
- `cmd/worker/main.go`: Entrypoint background consumer yang memproses antrean suara dari Redis ke database.
- `internal/database/`: Konfigurasi pool koneksi DB PostgreSQL, Redis client, dan automigration.
- `internal/middleware/`: Proteksi otentikasi JWT (`RequireAuth`), otorisasi role (`RequireAdmin`), recovery handler.
- `internal/routes/`: Registrasi rute publik, voter, dan admin.
- `internal/handlers/`: Pengolahan HTTP request/response.
- `internal/services/`: Logika bisnis dan enkripsi (misal: verifikasi kualifikasi vote, kalkulasi HMAC).
- `internal/models/`: Definisi struct GORM dan hook lifecycle (`BeforeCreate`, `BeforeSave`).
- `internal/response/`: Helper respons terstandar (`JSONSuccess`, `JSONCreated`, `JSONError`).

---

## 3. Skema Database & Entity Relationship Diagram (ERD)

Desain database dirancang secara khusus untuk memisahkan pencatatan *siapa yang telah memilih* dengan *calon mana yang dipilih* demi mewujudkan prinsip **Secret Ballot**.

### Diagram ERD (Mermaid)
```mermaid
erDiagram
    BATCHES ||--o{ USERS : "memiliki anggota"
    BATCHES ||--o{ BALLOTS : "demografi angkatan"
    ELECTIONS ||--o{ CANDIDATES : "memiliki kandidat"
    USERS ||--o{ CANDIDATES : "profil calon"
    ELECTIONS ||--o{ VOTER_LOGS : "dicatat pada"
    USERS ||--o{ VOTER_LOGS : "status memilih"
    ELECTIONS ||--o{ BALLOTS : "menerima suara"
    CANDIDATES ||--o{ BALLOTS : "menerima suara"

    BATCHES {
        uuid id PK
        varchar name "Unique"
        int number
        varchar branch "Check: Deli Serdang / Sukoharjo"
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    USERS {
        uuid id PK
        varchar name
        varchar email "Unique, Nullable"
        varchar number "Unique, Nullable"
        varchar password_hash
        varchar role "voter / admin"
        uuid id_batch FK "Nullable for admin"
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    ELECTIONS {
        uuid id PK
        varchar name "Unique"
        text description
        timestamp start_time
        timestamp end_time
        varchar status "inactive / active / complete"
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    CANDIDATES {
        uuid id PK
        uuid id_election FK "Unique composite with id_user"
        uuid id_user FK "Unique composite with id_election"
        varchar initials
        text vision
        text mission
        timestamp created_at
        timestamp updated_at
    }

    VOTER_LOGS {
        uuid id PK
        uuid user_id FK "Unique composite with election_id"
        uuid election_id FK "Unique composite with user_id"
        timestamp voted_at
    }

    BALLOTS {
        uuid id PK
        uuid election_id FK
        uuid candidate_id FK
        uuid batch_id FK
        varchar receipt_code "Unique"
        text signature "HMAC-SHA256"
    }

    AUDIT_LOGS {
        uuid id PK
        uuid user_id FK "Nullable"
        varchar user_name
        varchar user_role
        varchar action "CREATE / UPDATE / DELETE / LOGIN"
        varchar entity "user / batch / election / candidate / auth"
        varchar entity_id "Nullable"
        text details
        varchar ip_address
        text user_agent
        timestamp created_at
    }
```

> **Catatan Audit Trail & Anonimitas**:
> Tabel `AUDIT_LOGS` digunakan khusus untuk mencatat aktivitas administratif (CREATE, UPDATE, DELETE pada entitas `user`, `batch`, `election`, `candidate`) dan aktivitas `LOGIN`. Seluruh operasi pemungutan suara (`ballots` dan `voter_logs`) **secara ketat dikecualikan dari audit log** untuk menjamin tidak adanya korelasi antara identitas pemilih dan surat suara yang dicoblos (*secret ballot guarantee*).


---

## 4. Alur Asynchronous Ballot & Keamanan Kriptografi

```mermaid
sequenceDiagram
    autonumber
    actor Voter as Pemilih (Voter)
    participant API as REST API (:8080)
    participant DB as PostgreSQL
    participant Redis as Redis Queue
    participant Worker as Ballot Worker

    Voter->>API: POST /api/ballots (election_id, candidate_id)
    Note over API: Verifikasi JWT & Kualifikasi Pemilih
    API->>DB: Begin Transaction: INSERT INTO voter_logs
    alt Sudah Pernah Memilih
        DB-->>API: Conflict (Unique Constraint Violation)
        API-->>Voter: HTTP 409 Conflict ("Anda sudah memilih")
    else Berhasil Mencatat Log
        DB-->>API: Commit Success
        Note over API: Generate Receipt Code & Sign HMAC-SHA256
        API->>Redis: LPUSH ballot:queue {payload, signature}
        API-->>Voter: HTTP 201 Created (receipt_code, election_id)
    end

    loop Background Worker
        Worker->>Redis: BRPOP ballot:queue
        Note over Worker: Verifikasi Ulang Signature HMAC-SHA256
        Worker->>DB: INSERT INTO ballots
    end
```

### Kunci Keamanan Kerahasiaan Suara:
1. **Tidak Ada Foreign Key**: Tabel `ballots` sama sekali tidak memiliki kolom `user_id`.
2. **Integritas Tak Terbantahkan**: Signature ballot dihitung dengan:
   $$\text{HMAC-SHA256}(\text{election\_id} + \text{candidate\_id} + \text{batch\_id} + \text{receipt\_code},\, \text{BALLOT\_SECRET})$$
   Jika payload dimodifikasi di antrean Redis, signature tidak akan cocok dan worker akan menolak surat suara tersebut.
3. **Pencegahan Korelasi Waktu (*Timing Attack & Side-Channel Defense*)**:
   - Worker mengumpulkan antrean dalam batch (hingga 50 job atau timeout 10 detik).
   - Seluruh urutan job diacak menggunakan pengacakan urutan (`mrand.Shuffle`).
   - Setiap job diberikan jeda waktu acak (*cryptographic timing jitter*) sebesar 50–250 ms melalui fungsi `getRandomJitter()` sebelum di-*commit* ke PostgreSQL, sehingga cap waktu pencatatan di `voter_logs.voted_at` tidak dapat dikorelasikan secara temporal dengan persistensi di tabel `ballots`.

---

## 5. Konfigurasi Lingkungan (Environment Variables)

| Key | Tipe | Deskripsi |
| :--- | :--- | :--- |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | string | Kredensial koneksi PostgreSQL |
| `REDIS_HOST`, `REDIS_PASSWORD` | string | Kredensial koneksi Redis Server |
| `JWT_SECRET` | string | Kunci rahasia penandatanganan token JWT |
| `BALLOT_SECRET` | string | Kunci rahasia penandatanganan HMAC suara |
| `PORT` | int | Port HTTP server API (default `8080`) |
