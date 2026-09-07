# 📚 Dokumentasi API E-Voting IKA SMAUCTAF

Dokumentasi lengkap REST API untuk sistem backend E-Voting Ikatan Alumni SMA Unggulan CT Foundation (IKA SMAUCTAF).

---

## 🌐 Informasi Umum

- **Base URL:** `http://localhost:8080/api`
- **Format Data:** `application/json`
- **Standar Waktu:** ISO 8601 / RFC 3339 UTC (contoh: `2026-09-02T13:00:00Z`)

---

## 🔐 Autentikasi & Otorisasi

Sistem menggunakan **JWT (JSON Web Token)** untuk autentikasi dan otorisasi pengguna. Token diperoleh melalui endpoint `POST /api/login` dan berlaku selama 24 jam.

Untuk endpoint yang membutuhkan autentikasi, sertakan token pada HTTP Header:
```http
Authorization: Bearer <JWT_TOKEN>
```

### Tingkat Akses (Roles):
| Role | Deskripsi |
| :--- | :--- |
| **Publik** | Dapat diakses tanpa menyertakan token autentikasi. |
| **Voter** | Pengguna terdaftar (alumni) yang memiliki hak suara. |
| **Admin** | Administrator sistem dengan akses penuh ke manajemen data (`/api/admin/*`). |

---

## 📦 Standar Response API

Semua endpoint menghasilkan response seragam menggunakan format envelope:

### Respon Sukses (200 OK / 201 Created)
```json
{
  "status": "success",
  "code": 200,
  "message": "Deskripsi pesan sukses",
  "data": { ... },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

### Respon Error (400, 401, 403, 404, 409, 500)
```json
{
  "status": "error",
  "code": 400,
  "message": "Deskripsi pesan error",
  "errors": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 📑 Daftar Isi Endpoint

1. [Autentikasi](#1-autentikasi)
   - [`POST /api/login`](#post-apilogin)
2. [Manajemen Pemilihan (Elections)](#2-manajemen-pemilihan-elections)
   - [`GET /api/elections`](#get-apielections)
   - [`POST /api/admin/elections`](#post-apiadminelections)
   - [`PUT /api/admin/elections/:id`](#put-apiadminelectionsid)
   - [`DELETE /api/admin/elections/:id`](#delete-apiadminelectionsid)
3. [Manajemen Kandidat (Candidates)](#3-manajemen-kandidat-candidates)
   - [`GET /api/candidates`](#get-apicandidates)
   - [`POST /api/admin/candidates`](#post-apiadmincandidates)
   - [`PUT /api/admin/candidates/:id`](#put-apiadmincandidatesid)
   - [`DELETE /api/admin/candidates/:id`](#delete-apiadmincandidatesid)
4. [Manajemen Angkatan (Batches)](#4-manajemen-angkatan-batches)
   - [`GET /api/admin/batches`](#get-apiadminbatches)
   - [`POST /api/admin/batch`](#post-apiadminbatch)
   - [`POST /api/admin/batches` (Bulk)](#post-apiadminbatches-bulk)
   - [`PUT /api/admin/batch/:id`](#put-apiadminbatchid)
   - [`DELETE /api/admin/batch/:id`](#delete-apiadminbatchid)
5. [Manajemen Pengguna & Pemilih (Users)](#5-manajemen-pengguna--pemilih-users)
   - [`GET /api/admin/users`](#get-apiadminusers)
   - [`POST /api/admin/user`](#post-apiadminuser)
   - [`POST /api/admin/users` (Bulk)](#post-apiadminusers-bulk)
   - [`PUT /api/admin/user/:id`](#put-apiadminuserid)
   - [`DELETE /api/admin/user/:id`](#delete-apiadminuserid)
6. [Pemungutan Suara (Ballots)](#6-pemungutan-suara-ballots)
   - [`POST /api/ballots` (Coblos)](#post-apiballots)
   - [`GET /api/admin/ballots`](#get-apiadminballots)

---

## 1. Autentikasi

### `POST /api/login`
Melakukan login untuk mendapatkan token JWT akses (bisa untuk Admin maupun Voter).

- **Akses:** Publik
- **Headers:** `Content-Type: application/json`

#### Request Body
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `email` | string | Ya | Email terdaftar pengguna (format email valid) |
| `password` | string | Ya | Password akun pengguna |

```json
{
  "email": "voter@example.com",
  "password": "password123"
}
```

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

#### Error Response (401 Unauthorized)
```json
{
  "status": "error",
  "code": 401,
  "message": "Kredensial tidak valid",
  "errors": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 2. Manajemen Pemilihan (Elections)

### `GET /api/elections`
Mengambil seluruh daftar sesi pemilihan umum yang tersedia.

- **Akses:** Publik

#### Response (200 OK)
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
      "updated_at": "2026-08-30T10:00:00Z"
    }
  ],
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/elections`
Membuat agenda sesi pemilihan umum baru.

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Headers:** `Authorization: Bearer <TOKEN>`, `Content-Type: application/json`

#### Request Body
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `name` | string | Ya | Nama unik pemilihan |
| `description` | string | Tidak | Deskripsi agenda pemilihan |
| `start_time` | string (ISO 8601) | Ya | Waktu mulai pemungutan suara |
| `end_time` | string (ISO 8601) | Ya | Waktu selesai pemungutan suara |

```json
{
  "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029",
  "description": "Pemilihan raya ketua umum ikatan alumni periode 2026-2029.",
  "start_time": "2026-09-01T08:00:00Z",
  "end_time": "2026-09-01T17:00:00Z"
}
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "Pemilihan dibuat",
  "data": {
    "election_id": 1
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `PUT /api/admin/elections/:id`
Memperbarui informasi atau jadwal pemilihan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
{
  "name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029 (Perpanjangan Waktu)",
  "end_time": "2026-09-01T19:00:00Z"
}
```

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Pemilihan diperbarui",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `DELETE /api/admin/elections/:id`
Menghapus pemilihan secara *soft delete*.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Pemilihan dihapus",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 3. Manajemen Kandidat (Candidates)

### `GET /api/candidates`
Mengambil seluruh daftar kandidat beserta data profil alumni, angkatan, dan nama pemilihannya.

- **Akses:** Publik

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "initials": "PASLON 01",
      "user_name": "Rian Pratama",
      "batch_name": "Angkatan 3",
      "batch_number": "3",
      "vision": "Mewujudkan IKA SMAUCTAF yang inklusif dan kolaboratif.",
      "mission": "1. Membangun jejaring karier alumni.\n2. Mentoring beasiswa adik kelas.",
      "election_name": "Pemilihan Ketua Umum IKA SMAUCTAF 2026-2029"
    }
  ],
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/candidates`
Mendaftarkan calon kandidat ke dalam pemilihan.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `id_user` | uint | Ya | ID user yang dicalonkan |
| `id_election` | uint | Ya | ID pemilihan terkait |
| `initials` | string | Ya | Inisial / Nomor Paslon (maks 10 karakter) |
| `vision` | string | Ya | Visi kandidat |
| `mission` | string | Ya | Misi kandidat |

```json
{
  "id_user": 5,
  "id_election": 1,
  "initials": "PASLON 01",
  "vision": "Mewujudkan IKA SMAUCTAF yang inklusif dan kolaboratif.",
  "mission": "1. Membangun jejaring karier alumni.\n2. Mentoring beasiswa adik kelas."
}
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "Kandidat dibuat",
  "data": {
    "candidate_id": 1
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `PUT /api/admin/candidates/:id`
Memperbarui data visi, misi, atau inisial kandidat.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
{
  "id_user": 5,
  "id_election": 1,
  "initials": "PASLON 01",
  "vision": "Visi yang disempurnakan",
  "mission": "Misi yang disempurnakan"
}
```

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Kandidat diperbarui",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `DELETE /api/admin/candidates/:id`
Menghapus kandidat dari pemilihan.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Kandidat dihapus",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 4. Manajemen Angkatan (Batches)

> **Aturan Validasi:** Kolom `branch` wajib diisi salah satu dari: `"Deli Serdang"` atau `"Sukoharjo"`.

### `GET /api/admin/batches`
Mengambil daftar seluruh angkatan alumni.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "Angkatan 1 Deli Serdang",
      "branch": "Deli Serdang",
      "number": 1,
      "created_at": "2026-08-30T10:00:00Z",
      "updated_at": "2026-08-30T10:00:00Z"
    }
  ],
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/batch`
Menambahkan data satu angkatan.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
{
  "name": "Angkatan 5 Deli Serdang",
  "branch": "Deli Serdang",
  "number": 5
}
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "Batch dibuat",
  "data": {
    "batch_id": 5
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/batches` (Bulk)
Menambahkan banyak data angkatan sekaligus.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
[
  {
    "name": "Angkatan 6 Deli Serdang",
    "branch": "Deli Serdang",
    "number": 6
  },
  {
    "name": "Angkatan 7 Sukoharjo",
    "branch": "Sukoharjo",
    "number": 7
  }
]
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "Batches dibuat",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `PUT /api/admin/batch/:id`
Memperbarui data angkatan.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Batch diperbarui",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `DELETE /api/admin/batch/:id`
Menghapus angkatan berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "Batch dihapus",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 5. Manajemen Pengguna & Pemilih (Users)

### `GET /api/admin/users`
Mengambil seluruh daftar data akun pengguna.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "id_batch": 2,
      "number": "001/DS/2015",
      "role": "voter",
      "created_at": "2026-09-01T10:00:00Z",
      "updated_at": "2026-09-01T10:00:00Z"
    }
  ],
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/user`
Menambahkan satu user/pemilih baru.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `name` | string | Ya | Nama lengkap alumni |
| `email` | string | Ya | Email unik pengguna |
| `password` | string | Ya | Password awal pengguna |
| `id_batch` | uint | Ya | ID batch / angkatan pengguna |
| `number` | string | Ya | Nomor induk / NIS alumni unik |

```json
{
  "name": "Ahmad Fauzi",
  "email": "ahmad@example.com",
  "password": "password123",
  "id_batch": 1,
  "number": "002/DS/2014"
}
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "User dibuat",
  "data": {
    "user_id": 2
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `POST /api/admin/users` (Bulk)
Menambahkan banyak pengguna/pemilih sekaligus.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
[
  {
    "name": "User Satu",
    "email": "user1@example.com",
    "password": "password123",
    "id_batch": 1,
    "number": "003/DS/2014"
  },
  {
    "name": "User Dua",
    "email": "user2@example.com",
    "password": "password123",
    "id_batch": 1,
    "number": "004/DS/2014"
  }
]
```

#### Response (201 Created)
```json
{
  "status": "success",
  "code": 201,
  "message": "Users dibuat",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `PUT /api/admin/user/:id`
Memperbarui data user berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Request Body
```json
{
  "name": "Ahmad Fauzi (Updated)",
  "number": "002/DS/2014-REV"
}
```

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "User diperbarui",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

### `DELETE /api/admin/user/:id`
Menghapus user berdasarkan ID.

- **Akses:** Admin (`Bearer <TOKEN>`)

#### Response (200 OK)
```json
{
  "status": "success",
  "code": 200,
  "message": "User dihapus",
  "data": null,
  "timestamp": "2026-09-02T13:00:00Z"
}
```

---

## 6. Pemungutan Suara (Ballots)

### `POST /api/ballots`
Mengirimkan surat suara pemilih (*Cast Vote*).
Request ini akan memvalidasi hak suara voter secara langsung, mencatatnya di `voter_logs`, lalu memasukkan surat suara anonim ke antrean Redis `ballot:queue`.

- **Akses:** Voter Terautentikasi (`Bearer <TOKEN>`)
- **Headers:** `Authorization: Bearer <TOKEN>`, `Content-Type: application/json`

#### Request Body
| Field | Tipe | Wajib | Keterangan |
| :--- | :--- | :--- | :--- |
| `election_id` | uint | Ya | ID pemilihan yang sedang berlangsung |
| `candidate_id` | uint | Ya | ID kandidat yang dipilih |

```json
{
  "election_id": 1,
  "candidate_id": 2
}
```

#### Respon Sukses (201 Created)
Mengembalikan nomor resi unik (`receipt_code`) sebagai tanda bukti sah suara telah masuk antrean:
```json
{
  "status": "success",
  "code": 201,
  "message": "Ballot berhasil masuk antrean",
  "data": {
    "receipt_code": "BLT-7c3e9a110f82d4b9",
    "queued": true
  },
  "timestamp": "2026-09-02T13:00:00Z"
}
```

#### Kemungkinan Respon Error (400 Bad Request):
- **User sudah memilih sebelumnya (Anti-Double Voting):**
  ```json
  {
    "status": "error",
    "code": 400,
    "message": "user sudah melakukan voting pada pemilihan ini",
    "errors": null,
    "timestamp": "2026-09-02T13:00:00Z"
  }
  ```
- **Di luar jadwal pemilihan:**
  ```json
  {
    "status": "error",
    "code": 400,
    "message": "pemilihan belum dimulai",
    "errors": null,
    "timestamp": "2026-09-02T13:00:00Z"
  }
  ```
- **Admin mencoba mencoblos:**
  ```json
  {
    "status": "error",
    "code": 400,
    "message": "admin tidak dapat melakukan voting",
    "errors": null,
    "timestamp": "2026-09-02T13:00:00Z"
  }
  ```

---

### `GET /api/admin/ballots`
Mengambil data seluruh surat suara masuk untuk audit dan rekapitulasi.

- **Akses:** Admin (`Bearer <TOKEN>`)
- **Query Parameter (Opsional):** `?election_id=1`

#### Request Contoh
```http
GET /api/admin/ballots?election_id=1
Authorization: Bearer <ADMIN_JWT_TOKEN>
```

#### Response (200 OK)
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
        "initials": "PASLON 02",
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
  "timestamp": "2026-09-02T13:00:00Z"
}
```

