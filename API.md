# REST API Contract Specification (`API.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Base URL:** `/api/v1`  
**Format Pertukaran Data:** `application/json` (kecuali endpoint upload `multipart/form-data` dan endpoint streaming file biner).

---

## 1. API Conventions

### 1.1 Format Response JSON Standar

#### Response Sukses (Single Resource / Action)
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Algoritma & Struktur Data dengan Go"
  }
}
```

#### Response Sukses dengan Pagination (`meta`)
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Algoritma & Struktur Data dengan Go"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 145,
    "total_pages": 8
  }
}
```

#### Response Error Standar
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Data yang dikirim tidak valid.",
    "details": [
      {
        "field": "title",
        "message": "Judul wajib diisi"
      }
    ]
  }
}
```

### 1.2 Parameter Pagination & Sorting Umum
- `page`: nomor halaman (default: `1`, minimal `1`)
- `per_page`: jumlah item per halaman (default: `20`, maksimal `100`)
- `sort`: urutan hasil, misal `latest` (default), `oldest`, `popular_views`, `popular_downloads`, `relevance` (khusus pencarian `q`)

### 1.3 HTTP Status Codes

| Status Code | Makna | Penggunaan |
| :--- | :--- | :--- |
| `200 OK` | Sukses | GET, PUT/PATCH, Logout, atau operasi baca berhasil |
| `201 Created` | Resource dibuat | POST pembuatan entri katalog, user, atau bookmark baru |
| `206 Partial Content` | Streaming Parsial | `GET /files/:type/:id/preview` saat menerima header `Range` dari PDF viewer |
| `400 Bad Request` | Request tidak valid | Format JSON rusak, parameter query invalid, atau file tidak sesuai ekstensi/MIME |
| `401 Unauthorized` | Belum terautentikasi | Token JWT tidak ada, tidak valid, atau kedaluwarsa |
| `403 Forbidden` | Tidak punya izin | Role tidak mencukupi, bukan pemilik resource, atau mahasiswa mencoba mengunduh Skripsi *Read-Only* |
| `404 Not Found` | Tidak ditemukan | ID resource atau berkas fisik tidak ditemukan |
| `409 Conflict` | Konflik data | Email/NIM/NIDN duplikat, atau bookmark sudah ada |
| `413 Payload Too Large` | Ukuran file berlebih | Upload melebihi batas (`25 MB` Skripsi/E-Book, `15 MB` lainnya) |
| `422 Unprocessable Entity` | Validasi bisnis gagal | Misal: Jurnal `internal_student` tanpa file PDF, atau `external` tanpa URL/DOI |
| `500 Internal Server Error` | Kesalahan server | Error tak terduga di backend atau database |

---

## 2. Authentication & RBAC

### 2.1 Mekanisme Autentikasi (JWT Dual Token)
- Client mengirim Access Token pada header:
  `Authorization: Bearer <access_token>`
- **Access Token** berlaku singkat (`15 menit`) dan membawa klaim `sub` (User ID), `role` (`admin` | `dosen` | `mahasiswa`), `name`, dan `exp`.
- **Refresh Token** berlaku `7 hari`, digunakan pada endpoint `/auth/refresh` untuk mendapatkan pasangan Access & Refresh Token baru (*token rotation*).

### 2.2 Middleware Proteksi Route
1. **`OptionalAuth`:** Memeriksa header `Authorization` jika ada. Jika valid, menyisipkan konteks user (`user_id`, `role`); jika tidak ada, tetap meloloskan request sebagai `guest` (digunakan pada pencarian/detail metadata publik).
2. **`Authenticated`:** Wajib menyertakan Access Token valid (`mahasiswa`, `dosen`, atau `admin`). Mengembalikan `401` jika gagal.
3. **`DosenOrAdmin`:** Wajib role `dosen` atau `admin`. Mengembalikan `403` jika `mahasiswa`. Untuk operasi `PUT`/`DELETE` oleh `dosen`, handler memverifikasi kepemilikan (`created_by == current_user.id`) dan membatasi tipe (misal di `/library` dosen hanya boleh mengelola `teaching_material`, bukan `book`).
4. **`AdminOnly`:** Wajib role `admin`. Mengembalikan `403` untuk role selain `admin`.

### 2.3 Auth Endpoints

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/auth/login` | Public | Login dengan identifier (email / NIM / NIDN) & password |
| `POST` | `/auth/refresh` | Public | Tukar refresh token untuk Access + Refresh Token baru |
| `POST` | `/auth/logout` | `Authenticated` | Cabut refresh token aktif dari database |
| `GET` | `/auth/me` | `Authenticated` | Ambil profil user yang sedang login |
| `PUT` | `/auth/me/password` | `Authenticated` | Ganti password mandiri |

#### Contoh Request & Response: `POST /api/v1/auth/login`
**Request Body (`application/json`):**
```json
{
  "identifier": "202110370311001",
  "password": "PasswordRahasia123"
}
```
**Response (`200 OK`):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "d9f8a7c6-4b3a-4e2f-9a1b-1234567890ab",
    "expires_in": 900,
    "user": {
      "id": "8a1b2c3d-1111-2222-3333-444455556666",
      "name": "Budi Santoso",
      "email": "budi.santoso@kampus.ac.id",
      "identifier": "202110370311001",
      "role": "mahasiswa",
      "prodi_id": "11111111-2222-3333-4444-555566667777"
    }
  }
}
```

---

## 3. Endpoints per Resource

### 3.1 Beranda & Global Search

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/home` | `OptionalAuth` | Mengembalikan statistik ringkas katalog, 8–12 koleksi terbaru, dan 3 pengumuman terbaru |
| `GET` | `/search` | `OptionalAuth` | Pencarian global lintas katalog (FTS PostgreSQL) |
| `GET` | `/announcements` | Public | Daftar pengumuman |
| `POST` | `/announcements` | `AdminOnly` | Buat pengumuman baru |
| `PUT` | `/announcements/:id` | `AdminOnly` | Edit pengumuman |
| `DELETE` | `/announcements/:id` | `AdminOnly` | Hapus pengumuman |

#### Detail `GET /api/v1/search`
**Query Parameters:**
- `q`: kata kunci pencarian (judul, penulis, abstrak, kata kunci, ISBN/DOI, NIM)
- `type`: filter jenis koleksi (`all` | `book` | `teaching_material` | `journal` | `thesis` | `download`)
- `prodi_id`: UUID program studi
- `year`: tahun terbit / tahun lulus
- `page`, `per_page`, `sort`

**Contoh Response (`200 OK`):**
```json
{
  "success": true,
  "data": [
    {
      "id": "a1b2c3d4-0001-0002-0003-000000000001",
      "resource_type": "thesis",
      "title": "Optimasi Pencarian Katalog Menggunakan PostgreSQL Full-Text Search",
      "author": "Siti Aminah",
      "year": 2025,
      "prodi_name": "Teknik Informatika",
      "snippet": "...implementasi indeks GIN pada tsvector untuk mempercepat pencarian katalog...",
      "is_downloadable": false,
      "view_count": 124,
      "download_count": 0
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

### 3.2 Master Data (Prodi & Mata Kuliah)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/prodi` | Public | Daftar seluruh Program Studi |
| `POST` | `/prodi` | `AdminOnly` | Tambah Program Studi |
| `PUT` | `/prodi/:id` | `AdminOnly` | Update Program Studi |
| `DELETE` | `/prodi/:id` | `AdminOnly` | Hapus Program Studi |
| `GET` | `/courses` | Public | Daftar Mata Kuliah (filter `?prodi_id=&semester=`) |
| `POST` | `/courses` | `AdminOnly` | Tambah Mata Kuliah |
| `PUT` | `/courses/:id` | `AdminOnly` | Update Mata Kuliah |
| `DELETE` | `/courses/:id` | `AdminOnly` | Hapus Mata Kuliah |

---

### 3.3 Perpustakaan & Bahan Ajar (`/library`)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/library` | `OptionalAuth` | List koleksi (filter `?item_type=book\|teaching_material&prodi_id=&course_id=&year=&has_ebook=&q=`) |
| `GET` | `/library/:id` | `OptionalAuth` | Detail buku/e-book atau bahan ajar (menambah `view_count`) |
| `POST` | `/library` | `DosenOrAdmin` | Tambah Buku/E-Book (`AdminOnly`) atau Bahan Ajar (`DosenOrAdmin`) |
| `PUT` | `/library/:id` | `DosenOrAdmin` | Edit item (Dosen hanya untuk `teaching_material` miliknya) |
| `DELETE` | `/library/:id` | `DosenOrAdmin` | Hapus item (Dosen hanya untuk `teaching_material` miliknya) |

#### Contoh Request: `POST /api/v1/library` (Upload Bahan Ajar)
**Content-Type:** `multipart/form-data`
- `item_type`: `"teaching_material"`
- `title`: `"Modul 03 - Concurrency & Goroutines"`
- `author_name`: `"Dr. Hendra Wijaya"`
- `prodi_id`: `"11111111-2222-3333-4444-555566667777"`
- `course_id`: `"99999999-2222-3333-4444-555566667777"`
- `year`: `2026`
- `semester`: `4`
- `description`: `"Materi perkuliahan pemrograman paralel menggunakan Go."`
- `file`: *(binary `.pdf` / `.pptx` / `.docx`, maks 15 MB)*

*(Catatan: Untuk `item_type: "book"` yang hanya memiliki lokasi rak fisik tanpa e-book, field `file` bersifat opsional dan `shelf_location` diisi, misal `"Lt. 2 - Rak TI-04"`).*

**Response (`201 Created`):**
```json
{
  "success": true,
  "data": {
    "id": "c7d8e9f0-1234-5678-90ab-cdef12345678",
    "item_type": "teaching_material",
    "title": "Modul 03 - Concurrency & Goroutines",
    "author_name": "Dr. Hendra Wijaya",
    "prodi_id": "11111111-2222-3333-4444-555566667777",
    "course_id": "99999999-2222-3333-4444-555566667777",
    "year": 2026,
    "semester": 4,
    "has_file": true,
    "file_mime": "application/pdf",
    "file_size": 2450120,
    "shelf_location": null,
    "view_count": 0,
    "download_count": 0,
    "created_at": "2026-12-17T14:55:00+07:00"
  }
}
```

---

### 3.4 Jurnal (`/journals`)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/journals` | `OptionalAuth` | List jurnal (filter `?journal_type=internal_student\|external&prodi_id=&year=&q=`) |
| `GET` | `/journals/:id` | `OptionalAuth` | Detail jurnal (menambah `view_count`) |
| `POST` | `/journals` | `DosenOrAdmin` | Submit jurnal baru (`internal_student` wajib PDF; `external` wajib URL/DOI) |
| `PUT` | `/journals/:id` | `DosenOrAdmin` | Update jurnal (Dosen pemilik atau Admin) |
| `DELETE` | `/journals/:id` | `DosenOrAdmin` | Hapus jurnal (Dosen pemilik atau Admin) |
| `POST` | `/journals/:id/external-click` | `OptionalAuth` | Mencatat klik tautan eksternal (`download_count++`) dan mengembalikan URL tujuan |

#### Contoh Request A: `POST /api/v1/journals` (`internal_student` - Upload PDF)
**Content-Type:** `multipart/form-data`
- `journal_type`: `"internal_student"`
- `title`: `"Analisis Performa REST API Go vs Node.js"`
- `authors`: `"Rizky Pratama, M.Kom., Andi Saputra"`
- `prodi_id`: `"11111111-2222-3333-4444-555566667777"`
- `year`: `2026`
- `volume_issue`: `"Vol. 5 No. 2"`
- `abstract`: `"Penelitian ini membandingkan latensi dan penggunaan memori..."`
- `keywords`: `"golang, rest api, benchmark"`
- `file`: *(binary `.pdf`, wajib, maks 15 MB)*

#### Contoh Request B: `POST /api/v1/journals` (`external` - Link URL/DOI)
**Content-Type:** `application/json`
```json
{
  "journal_type": "external",
  "title": "Scalable Academic Digital Libraries Using Full-Text Indexing",
  "authors": "Dr. Hendra Wijaya, Prof. Ahmad Fauzi",
  "publisher_journal": "IEEE Access",
  "prodi_id": "11111111-2222-3333-4444-555566667777",
  "year": 2025,
  "volume_issue": "Vol. 13",
  "doi": "10.1109/ACCESS.2025.001234",
  "external_url": "https://ieeexplore.ieee.org/document/001234",
  "abstract": "This paper explores indexing strategies for digital repositories...",
  "keywords": "digital library, indexing, postgresql"
}
```
**Response (`201 Created`):**
```json
{
  "success": true,
  "data": {
    "id": "e1f2a3b4-5678-90ab-cdef-112233445566",
    "journal_type": "external",
    "title": "Scalable Academic Digital Libraries Using Full-Text Indexing",
    "doi": "10.1109/ACCESS.2025.001234",
    "external_url": "https://ieeexplore.ieee.org/document/001234",
    "has_file": false,
    "created_at": "2026-12-17T15:00:00+07:00"
  }
}
```

---

### 3.5 Skripsi (`/theses`)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/theses` | `OptionalAuth` | List arsip skripsi (filter `?prodi_id=&graduation_year=&q=`) |
| `GET` | `/theses/:id` | `OptionalAuth` | Detail skripsi lengkap dengan pembimbing & status `is_downloadable` (menambah `view_count`) |
| `POST` | `/theses` | `AdminOnly` | Tambah arsip skripsi (`multipart/form-data` dengan file PDF maks 25 MB) |
| `PUT` | `/theses/:id` | `AdminOnly` | Update metadata, file PDF, atau flag `is_downloadable` |
| `DELETE` | `/theses/:id` | `AdminOnly` | Hapus arsip skripsi |

#### Contoh Request: `POST /api/v1/theses`
**Content-Type:** `multipart/form-data`
- `title`: `"Rancang Bangun Sistem Informasi Geografis Pemetaan Kampus"`
- `author_name`: `"Dewi Lestari"`
- `nim`: `"202010370311088"`
- `prodi_id`: `"11111111-2222-3333-4444-555566667777"`
- `graduation_year`: `2025`
- `supervisor_1`: `"Dr. Hendra Wijaya, M.T."`
- `supervisor_2`: `"Rina Kusuma, M.Kom."`
- `is_downloadable`: `false` *(Read-Only untuk Mahasiswa)*
- `abstract`: `"Skripsi ini merancang peta interaktif berbasis web..."`
- `keywords`: `"gis, web, pemetaan"`
- `file`: *(binary `.pdf`, wajib, maks 25 MB)*

---

### 3.6 Pusat Unduhan (`/downloads`)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/downloads` | `OptionalAuth` | List dokumen pusat unduhan (filter `?category=template\|guideline\|form\|calendar&q=`) |
| `GET` | `/downloads/:id` | `OptionalAuth` | Detail dokumen |
| `POST` | `/downloads` | `AdminOnly` | Upload dokumen baru (`multipart/form-data`, maks 15 MB) |
| `PUT` | `/downloads/:id` | `AdminOnly` | Update metadata / ganti file dokumen |
| `DELETE` | `/downloads/:id` | `AdminOnly` | Hapus dokumen |

---

### 3.7 Bookmarks (`/bookmarks`)

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/bookmarks` | `Authenticated` | Daftar bookmark milik user login (filter opsional `?item_type=`) |
| `POST` | `/bookmarks` | `Authenticated` | Simpan koleksi ke bookmark |
| `DELETE` | `/bookmarks/:item_type/:item_id` | `Authenticated` | Hapus item dari bookmark user login |

#### Contoh Request: `POST /api/v1/bookmarks`
```json
{
  "item_type": "thesis",
  "item_id": "a1b2c3d4-0001-0002-0003-000000000001"
}
```
**Response (`201 Created`):**
```json
{
  "success": true,
  "data": {
    "id": "f9e8d7c6-1111-2222-3333-444455556666",
    "item_type": "thesis",
    "item_id": "a1b2c3d4-0001-0002-0003-000000000001",
    "created_at": "2026-12-17T15:05:00+07:00"
  }
}
```

---

### 3.8 Manajemen Pengguna (`/users`) — Admin Only

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/users` | `AdminOnly` | List akun pengguna (filter `?role=&is_active=&q=`) |
| `POST` | `/users` | `AdminOnly` | Buat akun baru (Mahasiswa / Dosen / Admin) |
| `PUT` | `/users/:id` | `AdminOnly` | Edit data atau role pengguna |
| `PATCH` | `/users/:id/status` | `AdminOnly` | Aktifkan / nonaktifkan akun (`{"is_active": false}`) |
| `POST` | `/users/:id/reset-password` | `AdminOnly` | Reset password pengguna oleh Admin |

---

### 3.9 File Streaming & Download (`/files`)

Seluruh berkas tersimpan di luar direktori publik dan **wajib** diakses melalui dua endpoint berikut:

| Method | Endpoint | Middleware | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/files/:type/:id/preview` | `Authenticated` | Streaming PDF inline untuk pratinjau di browser |
| `GET` | `/files/:type/:id/download` | `Authenticated` | Unduh file sebagai attachment dengan proteksi hak akses |

Parameter `:type` bernilai: `library` | `journal` | `thesis` | `download`.

#### Logika Backend pada `/files/:type/:id/preview`
1. Verifikasi JWT user (`Authenticated`). Jika tidak ada token -> `401 Unauthorized`.
2. Validasi `:type` dan ambil metadata file dari database. Jika tidak ada atau tidak punya file (misal `external` journal atau buku fisik tanpa e-book) -> `404 Not Found`.
3. Pastikan MIME type file adalah `application/pdf` (untuk file non-PDF seperti `.docx`/`.pptx` di Bahan Ajar/Pusat Unduhan, kembalikan `400 Bad Request` dengan pesan agar diunduh langsung).
4. **Counter Logic:** Lakukan increment `view_count` di database **hanya jika** request bukan lanjutan chunk `Range` (yaitu header `Range` kosong atau dimulai dari `bytes=0-`), agar satu sesi baca di `pdf.js` tidak menambah counter berkali-kali.
5. Sajikan file menggunakan `http.ServeContent` dengan header:
   - `Content-Type: application/pdf`
   - `Content-Disposition: inline; filename="<sanitized-filename>.pdf"`
   - `Cache-Control: private, no-store` (khususnya untuk Skripsi *Read-Only* agar tidak tersimpan bebas di cache proxy publik).

#### Logika Backend pada `/files/:type/:id/download`
1. Verifikasi JWT user (`Authenticated`).
2. Ambil metadata koleksi dari database. Jika file tidak tersedia -> `404 Not Found`.
3. **Proteksi Skripsi Read-Only:**
   - Jika `:type == "thesis"`, `thesis.is_downloadable == false`, dan `current_user.role == "mahasiswa"`:
   - Tolak request dengan status **`403 Forbidden`**:
     ```json
     {
       "success": false,
       "error": {
         "code": "READ_ONLY_RESTRICTED",
         "message": "Dokumen skripsi ini bersifat Read-Only dan hanya dapat dibaca melalui pratinjau."
       }
     }
     ```
   - *(Role `admin` dan `dosen` tetap diizinkan mengunduh).*
4. **Counter Logic:** Lakukan atomic increment `download_count = download_count + 1` di database.
5. Sajikan file dengan header:
   - `Content-Disposition: attachment; filename="<original-filename>"`
   - `Content-Type: <file_mime>`
   - `X-Content-Type-Options: nosniff`
