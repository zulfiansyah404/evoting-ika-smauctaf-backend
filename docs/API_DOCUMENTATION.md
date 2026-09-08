# 📚 Dokumentasi REST API - E-Voting IKA SMAUCTAF

Dokumentasi resmi REST API untuk sistem backend E-Voting Ikatan Alumni SMA Unggulan CT Foundation (IKA SMAUCTAF).

---

## 📋 Daftar Isi

1. [Arsitektur & Gambaran Umum](#1-arsitektur--gambaran-umum)
2. [Konfigurasi Lingkungan (Environment Variables)](#2-konfigurasi-lingkungan-environment-variables)
3. [Autentikasi & Otorisasi](#3-autentikasi--otorisasi)
4. [Standar Format Response](#4-standar-format-response)
5. [Daftar Endpoint](#5-daftar-endpoint)
   - [Auth](#31-auth)
   - [Elections (Pemilihan)](#52-elections-pemilihan)
   - [Candidates (Kandidat)](#53-candidates-kandidat)
   - [Batches (Angkatan)](#54-batches-angkatan)
   - [Users (Pengguna / Pemilih)](#55-users-pengguna--pemilih)
   - [Ballots (Pemungutan Suara)](#56-ballots-pemungutan-suara)
6. [Mekanisme Keamanan Pemungutan Suara (Asynchronous Ballot)](#6-mekanisme-keamanan-pemungutan-suara-asynchronous-ballot)
7. [Daftar Kode Status HTTP](#7-daftar-kode-status-http)

---

## 1. Arsitektur & Gambaran Umum

- **Base URL:** `http://localhost:8080/api`
- **Format Payload:** `application/json`
- **Format Waktu:** ISO 8601 / RFC 3339 UTC (contoh: `2026-09-07T15:00:00Z`)
- **Database:** PostgreSQL (ORM: GORM)
- **Message Broker / Cache:** Redis
- **Komponen Sistem:**
  1. **REST API Server** (`cmd/api/main.go`): Melayani seluruh HTTP request publik, voter, dan admin pada port `8080`.
  2. **Ballot Worker** (`cmd/worker/main.go`): Layanan latar belakang yang memproses antrean suara secara asinkron dari Redis (`ballot:queue`) ke PostgreSQL.

---

## 2. Konfigurasi Lingkungan (Environment Variables)

Variabel berikut dikonfigurasi melalui file `.env` pada root project backend:

| Variabel | Deskripsi | Default / Contoh |
| :--- | :--- | :--- |
| `DB_HOST` | Host PostgreSQL | `localhost` |
| `DB_PORT` | Port PostgreSQL | `5432` |
| `DB_USER` | Username database | `postgres` |
| `DB_PASSWORD` | Password database | `secret` |
| `DB_NAME` | Nama database | `evoting_smauctaf` |
| `REDIS_HOST` | Host & port Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Password Redis (opsional) | `""` |
| `JWT_SECRET` | Secret key penandatanganan token JWT | `super_secret_jwt_key` |
| `BALLOT_SECRET` | Secret key HMAC-SHA256 untuk tanda tangan ballot | `super_secret_ballot_key` |
| `EMAIL_ADMIN` | Email akun superadmin default (auto-seed) | `admin@smauctaf.sch.id` |
| `PASSWORD_ADMIN` | Password superadmin default | `admin123` |

---

## 3. Autentikasi & Otorisasi

Sistem menggunakan **JWT (JSON Web Token)** berbasis algoritma `HMAC-SHA256 (HS256)`. Token didapatkan melalui endpoint `POST /api/login` dengan masa aktif **24 jam**.

### Format Header
Untuk endpoint terproteksi, sertakan token pada header HTTP:
```http
Authorization: Bearer <JWT_TOKEN>
```

### Hak Akses (Roles)
- **Public:** Dapat diakses tanpa token (misal: login, melihat sesi pemilihan, melihat kandidat).
- **Voter:** Pengguna alumni terdaftar yang memiliki hak suara (dapat mengakses `POST /api/ballots`).
- **Admin:** Administrator sistem yang memiliki akses ke seluruh manajemen resource di `/api/admin/*`.

---

## 4. Standar Format Response

Semua endpoint menghasilkan response seragam dalam format JSON Envelope.

### Respon Sukses (200 OK / 201 Created)
```json
{
  "status": "success",
  "code": 200,
  "message": "Deskripsi pesan sukses",
  "data": { ... },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

### Respon Error Envelope (400, 401, 403, 404, 409, 500)
```json
{
  "status": "error",
  "code": 400,
  "message": "Deskripsi pesan error",
  "errors": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

> **Catatan Middleware:** Khusus penolakan dari middleware autentikasi/otorisasi yang belum mencapai handler (misal token kosong atau bukan admin), response berbentuk:
> ```json
> {
>   "error": "Token tidak valid"
> }
> ```
> atau
> ```json
> {
>   "error": "Akses ditolak, Anda bukan admin"
> }
> ```

---

## 5. Daftar Endpoint

### 5.1 Auth

#### `POST /api/login`
Melakukan otentikasi akun pengguna (Admin maupun Voter) dan mengembalikan token JWT.

- **Akses:** Public
- **Headers:** `Content-Type: application/json`

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `identifier` | string | Opsional* | Email terdaftar ATAU Nomor Telepon/HP terdaftar |
| `email` | string | Opsional* | Email terdaftar (bila tidak menggunakan `identifier`) |
| `number` | string | Opsional* | Nomor Telepon/HP terdaftar (bila tidak menggunakan `identifier`) |
| `password` | string | Ya | Password akun pengguna |

*\*Minimal salah satu dari `identifier`, `email`, atau `number` wajib disertakan.*

```json
{
  "identifier": "081234567890",
  "password": "password123"
}
```
*atau:*
```json
{
  "email": "alumni@smauctaf.sch.id",
  "password": "password123"
}
```

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

**Response Error (401 Unauthorized):**
```json
{
  "status": "error",
  "code": 401,
  "message": "Kredensial tidak valid",
  "errors": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

### 5.2 Elections (Pemilihan)

#### `GET /api/elections`
Mengambil semua daftar agenda pemilihan yang terdaftar.

- **Akses:** Public

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029",
      "description": "Pemilihan raya ketua umum ikatan alumni periode 2026-2029.",
      "start_time": "2026-09-01T08:00:00Z",
      "end_time": "2026-09-01T17:00:00Z",
      "created_at": "2026-08-30T10:00:00Z",
      "updated_at": "2026-08-30T10:00:00Z",
      "deleted_at": null
    }
  ],
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/elections`
Membuat agenda sesi pemilihan umum baru.

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Headers:** `Authorization: Bearer <TOKEN>`, `Content-Type: application/json`

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `name` | string | Ya | Nama unik sesi pemilihan |
| `description` | string | Tidak | Deskripsi agenda pemilihan |
| `start_time` | string (ISO 8601) | Ya | Waktu mulai pemungutan suara |
| `end_time` | string (ISO 8601) | Ya | Waktu berakhir pemungutan suara |

```json
{
  "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029",
  "description": "Pemilihan raya ketua umum ikatan alumni periode 2026-2029.",
  "start_time": "2026-09-01T08:00:00Z",
  "end_time": "2026-09-01T17:00:00Z"
}
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "Pemilihan dibuat",
  "data": {
    "election_id": 1
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `PUT /api/admin/elections/:id`
Memperbarui informasi atau rentang waktu pemilihan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
```json
{
  "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029 (Revisi)",
  "end_time": "2026-09-01T20:00:00Z"
}
```

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Pemilihan diperbarui",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `DELETE /api/admin/elections/:id`
Menghapus sesi pemilihan berdasarkan ID secara *soft-delete*.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Pemilihan dihapus",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

### 5.3 Candidates (Kandidat)

#### `GET /api/candidates`
Mengambil seluruh daftar kandidat beserta data relasi nama user, angkatan (batch), dan nama pemilihannya.

- **Akses:** Public

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "initials": "01",
      "user_name": "Rian Pratama",
      "batch_name": "Angkatan 3 Deli Serdang",
      "batch_number": "3",
      "vision": "Mewujudkan IKA SMAUCTAF yang inklusif dan kolaboratif.",
      "mission": "1. Membangun jejaring karier alumni.\n2. Mentoring beasiswa adik kelas.",
      "election_name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029"
    }
  ],
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/candidates`
Mendaftarkan calon kandidat ke dalam pemilihan.

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Headers:** `Authorization: Bearer <TOKEN>`, `Content-Type: application/json`

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `id_user` | uint | Ya | ID user yang dicalonkan |
| `id_election` | uint | Ya | ID agenda pemilihan terkait |
| `initials` | string | Ya | Inisial / Nomor Paslon (maks 10 karakter) |
| `vision` | string | Ya | Visi kandidat |
| `mission` | string | Ya | Misi kandidat |

```json
{
  "id_user": 5,
  "id_election": 1,
  "initials": "01",
  "vision": "Mewujudkan IKA SMAUCTAF yang inklusif dan kolaboratif.",
  "mission": "1. Membangun jejaring karier alumni.\n2. Mentoring beasiswa adik kelas."
}
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "Kandidat dibuat",
  "data": {
    "candidate_id": 1
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `PUT /api/admin/candidates/:id`
Memperbarui data kandidat (visi, misi, inisial, dsb).

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
```json
{
  "id_user": 5,
  "id_election": 1,
  "initials": "01",
  "vision": "Visi yang disempurnakan",
  "mission": "Misi yang disempurnakan"
}
```

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Kandidat diperbarui",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `DELETE /api/admin/candidates/:id`
Menghapus kandidat dari pemilihan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Kandidat dihapus",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

### 5.4 Batches (Angkatan)

> **Aturan Validasi Kolom `branch`:** Nilai kolom `branch` wajib salah satu dari:
> - `"Deli Serdang"`
> - `"Sukoharjo"`

#### `GET /api/admin/batches`
Mengambil seluruh daftar angkatan alumni.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "Angkatan 1 Deli Serdang",
      "number": 1,
      "branch": "Deli Serdang",
      "created_at": "2026-08-30T10:00:00Z",
      "updated_at": "2026-08-30T10:00:00Z",
      "deleted_at": null
    }
  ],
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/batch`
Menambahkan satu data angkatan baru.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `name` | string | Ya | Nama unik angkatan |
| `number` | uint | Ya | Nomor angkatan (contoh: 1, 2, dst) |
| `branch` | string | Ya | Cabang kampus: `"Deli Serdang"` atau `"Sukoharjo"` |

```json
{
  "name": "Angkatan 5 Deli Serdang",
  "number": 5,
  "branch": "Deli Serdang"
}
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "Batch dibuat",
  "data": {
    "batch_id": 5
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

**Response Error (409 Conflict):**
```json
{
  "status": "error",
  "code": 409,
  "message": "Batch dengan nama yang sama sudah ada",
  "errors": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/batches` (Bulk)
Menambahkan banyak data angkatan sekaligus dalam satu request.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
```json
[
  {
    "name": "Angkatan 6 Deli Serdang",
    "number": 6,
    "branch": "Deli Serdang"
  },
  {
    "name": "Angkatan 7 Sukoharjo",
    "number": 7,
    "branch": "Sukoharjo"
  }
]
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "Batches dibuat",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `PUT /api/admin/batch/:id`
Memperbarui data angkatan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Batch diperbarui",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `DELETE /api/admin/batch/:id`
Menghapus angkatan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "Batch dihapus",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

### 5.5 Users (Pengguna / Pemilih)

#### `GET /api/admin/users`
Mengambil daftar seluruh pengguna terdaftar.
Mengambil daftar pengguna terdaftar dengan dukungan penyaringan (*filter*).

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Query Parameters (Opsional):**
  - `batch_name`: Filter berdasarkan nama angkatan (contoh: `?batch_name=Asteroid`)
  - `id_batch` / `batch_id`: Filter berdasarkan ID angkatan (contoh: `?id_batch=9`)
  - `role`: Filter berdasarkan peran pengguna: `voter` atau `admin` (contoh: `?role=voter`)
  - `search` / `q`: Pencarian kata kunci pada nama, email, atau nomor HP/NIS (contoh: `?search=budi`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@smauctaf.sch.id",
      "number": "001/DS/2015",
      "id_batch": 2,
      "role": "voter",
      "created_at": "2026-09-01T10:00:00Z",
      "updated_at": "2026-09-01T10:00:00Z",
      "deleted_at": null
    }
  ],
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/user`
Menambahkan satu akun pemilih / pengguna baru.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `name` | string | Ya | Nama lengkap pengguna |
| `email` | string | Opsional* | Email unik pengguna |
| `number` | string | Opsional* | Nomor Telepon / HP unik pengguna |
| `password` | string | Ya | Password awal (akan otomatis di-hash bcrypt) |
| `id_batch` | uint | Ya (voter) | ID angkatan yang valid (opsional jika role admin) |
| `role` | string | Opsional | Peran pengguna: `"voter"` (default) atau `"admin"` |

*\*Minimal salah satu dari `email` atau `number` wajib diisi.*

```json
{
  "name": "Ahmad Fauzi",
  "email": "ahmad@smauctaf.sch.id",
  "number": "081234567890",
  "password": "password123",
  "id_batch": 1,
  "role": "voter"
}
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "User dibuat",
  "data": {
    "user_id": 2
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

**Response Error (409 Conflict):**
```json
{
  "status": "error",
  "code": 409,
  "message": "Email sudah digunakan",
  "errors": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `POST /api/admin/users` (Bulk)
Menambahkan banyak data pengguna sekaligus.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
```json
[
  {
    "name": "Alumni Satu",
    "email": "alumni1@smauctaf.sch.id",
    "password": "password123",
    "id_batch": 1,
    "number": "003/DS/2014"
  },
  {
    "name": "Alumni Dua",
    "email": "alumni2@smauctaf.sch.id",
    "password": "password123",
    "id_batch": 1,
    "number": "004/DS/2014"
  }
]
```

**Response Success (201 Created):**
```json
{
  "status": "success",
  "code": 201,
  "message": "Users dibuat",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `PUT /api/admin/user/:id`
Memperbarui data pengguna berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

**Request Body:**
```json
{
  "name": "Ahmad Fauzi (Diperbarui)",
  "number": "002/DS/2014-REV"
}
```

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "User diperbarui",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

#### `DELETE /api/admin/user/:id`
Menghapus pengguna berdasarkan ID (*soft-delete*).

- **Akses:** Admin (`Bearer <TOKEN>`)

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "User dihapus",
  "data": null,
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

### 5.6 Ballots (Pemungutan Suara)

#### `POST /api/ballots` (Coblos / Submit Suara)
Mengirimkan pilihan surat suara pemilih (*Cast Vote*).
Proses ini memvalidasi hak pilih pemilih secara sinkron, mencatat status pemilih pada `voter_logs` untuk mencegah pemilihan ganda, lalu memasukkan surat suara anonim ke dalam antrean Redis `ballot:queue`.

- **Akses:** Voter Terautentikasi (`Bearer <TOKEN>`)
- **Headers:** `Authorization: Bearer <TOKEN>`, `Content-Type: application/json`

**Request Body:**
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `election_id` | uint | Ya | ID agenda pemilihan yang aktif |
| `candidate_id` | uint | Ya | ID kandidat yang dipilih |

```json
{
  "election_id": 1,
  "candidate_id": 2
}
```

**Response Success (201 Created):**
Mengembalikan `receipt_code` unik sebagai bukti sah suara telah masuk antrean:
```json
{
  "status": "success",
  "code": 201,
  "message": "Ballot berhasil masuk antrean",
  "data": {
    "receipt_code": "BLT-7c3e9a110f82d4b9",
    "queued": true
  },
  "timestamp": "2026-09-07T15:00:00Z"
}
```

**Kemungkinan Respon Error (400 Bad Request):**

1. **Pemilih sudah menggunakan hak suaranya (*Double Voting*):**
   ```json
   {
     "status": "error",
     "code": 400,
     "message": "user sudah melakukan voting pada pemilihan ini",
     "errors": null,
     "timestamp": "2026-09-07T15:00:00Z"
   }
   ```

2. **Di luar jadwal pemilihan:**
   ```json
   {
     "status": "error",
     "code": 400,
     "message": "pemilihan belum dimulai",
     "errors": null,
     "timestamp": "2026-09-07T15:00:00Z"
   }
   ```
   *(atau `"pemilihan sudah berakhir"` jika waktu telah lewat)*

3. **Akun Admin mencoba melakukan voting:**
   ```json
   {
     "status": "error",
     "code": 400,
     "message": "admin tidak dapat melakukan voting",
     "errors": null,
     "timestamp": "2026-09-07T15:00:00Z"
   }
   ```

---

#### `GET /api/admin/ballots`
Mengambil data seluruh surat suara masuk untuk audit dan rekapitulasi perolehan suara.

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Query Parameter (Opsional):**
  - `election_id` (uint): Filter berdasarkan ID pemilihan tertentu (misal: `?election_id=1`)

**Contoh Request:**
```http
GET /api/admin/ballots?election_id=1
Authorization: Bearer <ADMIN_JWT_TOKEN>
```

**Response Success (200 OK):**
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "election_id": 1,
      "election": {
        "id": 1,
        "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029",
        "description": "Pemilihan raya ketua umum...",
        "start_time": "2026-09-01T08:00:00Z",
        "end_time": "2026-09-01T17:00:00Z"
      },
      "candidate_id": 2,
      "candidate": {
        "id": 2,
        "initials": "02",
        "vision": "Mewujudkan IKA SMAUCTAF yang inklusif dan kolaboratif.",
        "mission": "1. Membangun jejaring karier alumni."
      },
      "batch_id": 1,
      "batch": {
        "id": 1,
        "name": "Angkatan 1 Deli Serdang",
        "branch": "Deli Serdang",
        "number": 1
      },
      "receipt_code": "BLT-7c3e9a110f82d4b9",
      "signature": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "created_at": "2026-09-01T08:15:30Z"
    }
  ],
  "timestamp": "2026-09-07T15:00:00Z"
}
```

---

## 6. Mekanisme Keamanan Pemungutan Suara (Asynchronous Ballot)

Untuk menjamin asas **LUBER JURDIL** (Langsung, Umum, Bebas, Rahasia, Jujur, dan Adil) serta kerahasiaan pilihan voter:

```
[Voter Web Client]
       │
       ▼ (1) POST /api/ballots
[REST API Handler]
       ├─► (2) Validasi: Periode Pemilihan & Hak Pilih Voter
       ├─► (3) Simpan ke `voter_logs` (Anti-Double Voting)
       ├─► (4) Buat Receipt Code & HMAC-SHA256 Signature (Tanpa identitas User)
       └─► (5) Enqueue Anonymous Ballot Job ke Redis (`ballot:queue`)
                 │
                 ▼
          [Redis Queue]
                 │
                 ▼ (BLPop)
       [Ballot Background Worker]
                 ├─► (6) Jitter Sleep (50ms - 250ms) -> Memutus korelasi waktu
                 ├─► (7) Validasi Ulang Jadwal & HMAC Signature
                 └─► (8) Commit ke Tabel `ballots` di PostgreSQL
```

1. **Pemisahan Identitas Pemilih (Anonymity):**
   Tabel `ballots` sama sekali tidak menyimpan `user_id`. Yang tersimpan hanyalah `election_id`, `candidate_id`, `batch_id` (untuk statistik partisipasi angkatan), `receipt_code`, dan `signature`.
2. **Pencegahan Pemilihan Ganda (Anti-Double Voting):**
   Tabel `voter_logs` dengan constraint unik `(user_id, election_id)` mencatat pemilih yang sudah memberikan suaranya sebelum job diteruskan ke Redis.
3. **Integritas Suara (HMAC-SHA256 Signature):**
   Setiap surat suara ditandatangani menggunakan `BALLOT_SECRET`. Worker akan memverifikasi integritas signature sebelum menyimpannya ke database.
4. **Pemutusan Korelasi Waktu (Random Jitter):**
   Worker menerapkan jeda acak (*random delay* 50ms - 250ms) sebelum memproses surat suara untuk mengaburkan relasi timestamp antara catatan di `voter_logs` dan data di `ballots`.

---

## 7. Daftar Kode Status HTTP

| Status Code | Arti | Keterangan |
| :--- | :--- | :--- |
| `200 OK` | Sukses | Request berhasil diproses (misal: GET, PUT, DELETE). |
| `201 Created` | Berhasil Dibuat | Data resource baru berhasil dibuat atau suara masuk antrean. |
| `400 Bad Request` | Permintaan Tidak Valid | Parameter/body tidak valid, di luar jadwal pemilihan, atau duplikasi suara. |
| `401 Unauthorized` | Belum Login / Tidak Sah | Token tidak ada, tidak valid, expired, atau kredensial login salah. |
| `403 Forbidden` | Akses Ditolak | Pengguna memiliki token valid namun tidak memiliki hak akses (bukan admin). |
| `404 Not Found` | Tidak Ditemukan | Resource ID yang dicari tidak ditemukan. |
| `409 Conflict` | Konflik Data | Pelanggaran nilai unik (misal: email, NIS/number, atau nama batch sudah ada). |
| `500 Internal Server Error` | Kesalahan Server | Kegagalan internal database, Redis, atau server error. |

