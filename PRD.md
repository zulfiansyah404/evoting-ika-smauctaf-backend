# Product Requirements Document (PRD) - E-Voting Backend REST API & Worker

**Aplikasi**: Backend REST API & Asynchronous Ballot Worker  
**Repositori**: `evoting-ika-smauctaf-backend`  
**Sasaran**: Menyediakan layanan backend yang aman, terisolasi, berkecepatan tinggi, dan menjamin prinsip kedaulatan surat suara rahasia (*cryptographic secret ballot*) untuk pemilihan Ketua Ikatan Alumni SMA Unggulan CT Foundation (IKA SMAUCTAF).

---

## 1. Sasaran Produk (Product Goals)
1. **Anonimitas Mutlak (*Secret Ballot*)**: Menjamin bahwa pilihan calon ketua oleh seorang alumni tidak dapat dihubungkan dengan identitasnya (*unlinkable voter-to-ballot*).
2. **Integritas Suara (*One Person, One Vote*)**: Memastikan 1 pemilih yang berhak hanya dapat menyalurkan 1 suara pada satu sesi pemilihan.
3. **Ketahanan Beban Tinggi (*High Concurrency*)**: Mampu menerima ratusan suara secara bersamaan tanpa *database locking* atau *request timeout* melalui *offloading* antrean Redis.
4. **Auditabilitas Digital (*HMAC Authenticated Receipts*)**: Menghasilkan kode bukti tanda terima digital yang dapat diverifikasi keasliannya oleh pemilih maupun auditor.

---

## 2. Aktor & Hak Akses (User Roles & Permissions)

| Role | Deskripsi | Otorisasi Endpoint |
| :--- | :--- | :--- |
| **Public** | Tamu / Klien yang belum terotentikasi | `POST /api/login`, `GET /api/elections`, `GET /api/candidates`, `GET /api/batches` |
| **Voter** | Alumni terdaftar yang memiliki hak suara | Semua endpoint Public + `POST /api/ballots` (pemungutan suara), `GET /api/profile` |
| **Admin** | Panitia / Penyelenggara Pemilihan | Seluruh endpoint manajerial di `/api/admin/*` (CRUD Election, Candidate, Batch, User, Audit Logs, Rekapitulasi Suara) |

---

## 3. Spesifikasi Kebutuhan Fungsional (Functional Requirements)

### A. Modul Autentikasi (`internal/handlers/user.go`)
- **Login Multi-Identifier**: Menerima request login berupa `identifier` (dapat berupa alamat email terdaftar atau nomor telepon aktif) dan `password`.
- **Verifikasi Kredensial**: Memeriksa hash password dengan `bcrypt`.
- **Penerbitan JWT**: Menghasilkan token JWT (algoritma HS256) dengan masa berlaku 24 jam berisi klaim: `user_id`, `role`, `name`, `batch_id`, `batch_name`, `batch_number`, dan `batch_branch`.

### B. Modul Sesi Pemilihan / Elections (`internal/handlers/election.go`)
- **Status Lifecycle**:
  - `inactive`: Sesi pemilihan baru dibuat / belum dibuka.
  - `active`: Sesi pemungutan suara sedang berlangsung.
  - `complete`: Sesi pemilihan selesai; pemungutan suara ditutup permanen.
- **Validasi Waktu**: Memvalidasi `start_time` dan `end_time` berformat ISO 8601 UTC.
- **Admin Kontrol**: Admin dapat membuat, mengubah data, memperbarui status, serta menghapus pemilihan (soft delete).

### C. Modul Kandidat / Candidates (`internal/handlers/candidate.go`)
- **Kandidat Terikat Pemilihan**: Setiap kandidat terdaftar pada suatu `id_election` dan terikat dengan akun `id_user`.
- **Atribut Profil**: Menyimpan visi, misi, dan inisial calon ketua.
- **Integritas Relasi**: Satu user hanya dapat menjadi kandidat satu kali dalam satu pemilihan (`uniqueIndex: idx_election_user`).

### D. Modul Pemungutan Suara / Ballots (`internal/handlers/ballot.go` & `services/ballot.go`)
- **Validasi Kualifikasi Pemilih**:
  1. Pengguna wajib memiliki role `voter`.
  2. Pemilihan wajib berstatus `active`.
  3. Waktu request wajib berada di dalam jendela `start_time` $\le \text{now} \le \text{end_time}$.
  4. Pengguna belum pernah tercatat di `voter_logs` untuk pemilihan tersebut.
- **Pencegahan Double Voting**:
  - Menyimpan catatan ke `voter_logs` (`user_id`, `election_id`, `voted_at`). Jika terjadi tabrakan transaksi, rollback dan kembalikan HTTP 409 Conflict.
- **Penandatanganan Digital (HMAC-SHA256)**:
  - Generate `receipt_code` acak (UUID / NanoID unik).
  - Hitung HMAC signature dengan formula:
    $$\text{Signature} = \text{HMAC-SHA256}(\text{election\_id} + \text{candidate\_id} + \text{batch\_id} + \text{receipt\_code},\, \text{BALLOT\_SECRET})$$
- **Enqueueing Asinkron ke Redis**:
  - Masukkan payload ballot ke Redis List `ballot:queue` (LPUSH).
  - Segera kembalikan HTTP 201 Created dengan data `receipt_code` dan `election_id` ke pemilih tanpa menunggu write PostgreSQL.

### E. Background Ballot Worker (`cmd/worker/main.go`)
- Berjalan sebagai daemon independen.
- Membaca antrean Redis `ballot:queue` dalam batch (hingga 50 job atau timeout 10 detik).
- **Pengacakan & Timing Jitter**: Mengacak urutan batch (`mrand.Shuffle`) dan menerapkan jeda waktu acak 50–250 ms (`getRandomJitter`) sebelum menyimpan ke DB guna mencegah serangan korelasi waktu (*timing attacks*).
- Memverifikasi ulang HMAC signature payload. Jika valid, simpan ke tabel `ballots` di PostgreSQL.
- Mencegah *race condition* dan memastikan *zero data loss*.

### F. Modul Manajemen Master Data (`internal/handlers/batch.go` & `user.go`)
- **Batch / Angkatan**: Mengelola nama angkatan, nomor angkatan, dan cabang asal (`Deli Serdang` atau `Sukoharjo`).
- **User / Pemilih**:
  - Admin dapat mendaftarkan akun pemilih baru secara individual.
  - Validasi bahwa pemilih bertipe `voter` wajib memiliki relasi `id_batch`, sedangkan `admin` tidak terikat angkatan.

### G. Modul Audit Trail (`internal/handlers/audit.go` & `services/audit.go`)
- **Pencatatan Aktivitas Non-Voting**: Mencatat aktivitas administratif (CREATE, UPDATE, DELETE pada entitas `user`, `batch`, `election`, `candidate`) dan `LOGIN` secara persisten pada tabel `audit_logs`.
- **Eksklusi Mutlak Pemungutan Suara**: Pemungutan suara (`ballots`, `voter_logs`) dilarang keras dicatat dalam audit trail demi menjamin integritas kerahasiaan pilihan (*secret ballot*).
- **Asinkron & Non-Blocking**: Pencatatan audit dijalankan pada background goroutine agar tidak membebani durasi respon HTTP client.
- **Pencarian & Paginasi**: Endpoint `GET /api/admin/audit-logs` mendukung penyaringan berdasarkan `entity`, `action`, pencarian kata kunci (`search`), dan paginasi standar (`page`, `limit`).

---

## 4. Persyaratan Non-Fungsional (Non-Functional Requirements)

1. **Keamanan & Kriptografi**:
   - Tidak ada foreign key atau relasi langsung antara tabel `voter_logs` dan `ballots`.
   - Secret key (`JWT_SECRET`, `BALLOT_SECRET`) wajib dibaca dari Environment Variables.
2. **Kinerja & Skalabilitas**:
   - Waktu respons endpoint `POST /api/ballots` $\le 100\text{ ms}$ (berkat asinkronisasi Redis).
3. **Format Respons Standar**:
   - Seluruh endpoint wajib membungkus output dengan schema `internal/response` (`status`, `code`, `message`, `data`, `errors`, `timestamp`).
