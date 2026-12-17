# System Architecture Specification (`ARCHITECTURE.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Pola Arsitektur:** Modular Layered Architecture (Go) + Feature-Based SPA (React)

---

## 1. Directory Structure

Struktur proyek mengikuti *Standard Go Project Layout* yang bersih dan memisahkan kode backend, skema SQL, penyimpanan file, serta kode frontend `web/`.

```text
repotif/
├── cmd/
│   └── api/
│       └── main.go                 # Entrypoint aplikasi: load config, init DB, wire DI, start HTTP server & graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go               # Struct konfigurasi env (DB_DSN, JWT_SECRET, STORAGE_DIR, MAX_UPLOAD_MB)
│   ├── domain/
│   │   ├── errors.go               # Sentinel domain errors (ErrNotFound, ErrForbidden, ErrConflict, dll.)
│   │   ├── user.go                 # Entity User, Role, RefreshToken
│   │   ├── catalog.go              # Entity LibraryItem, Journal, Thesis, DownloadItem, Bookmark, Prodi, Course
│   │   └── search.go               # DTO hasil pencarian global & statistik beranda
│   ├── repository/
│   │   ├── db/                     # Kode hasil generate `sqlc` (JANGAN diedit manual)
│   │   └── postgres/               # Wrapper repository yang memetakan hasil `sqlc` ke `internal/domain`
│   ├── service/
│   │   ├── auth_service.go         # Login, Argon2id verify, JWT issue/refresh rotation, logout
│   │   ├── catalog_service.go      # Business logic Perpustakaan, Jurnal, Skripsi, Pusat Unduhan, Search
│   │   ├── file_service.go         # Validasi file upload, orkestrasi StorageProvider, proteksi read-only, counter
│   │   └── admin_service.go        # Manajemen user, prodi, mata kuliah, pengumuman
│   ├── handler/
│   │   ├── router.go               # Registrasi route `chi/v5` & pengelompokan middleware
│   │   ├── auth_handler.go         # HTTP handler /auth/*
│   │   ├── home_handler.go         # HTTP handler /home & /search
│   │   ├── library_handler.go      # HTTP handler /library/*
│   │   ├── journal_handler.go      # HTTP handler /journals/*
│   │   ├── thesis_handler.go       # HTTP handler /theses/*
│   │   ├── download_handler.go     # HTTP handler /downloads/*
│   │   ├── bookmark_handler.go     # HTTP handler /bookmarks/*
│   │   ├── file_handler.go         # HTTP handler /files/:type/:id/preview & /download
│   │   └── admin_handler.go        # HTTP handler /users, /prodi, /courses, /announcements
│   ├── middleware/
│   │   ├── auth.go                 # OptionalAuth, Authenticated, DosenOrAdmin, AdminOnly
│   │   ├── logger.go               # Request ID injection & HTTP access logging via `log/slog`
│   │   ├── cors.go                 # Konfigurasi CORS untuk frontend Vite / domain produksi
│   │   └── recover.go              # Panic recovery agar server tidak crash
│   ├── storage/
│   │   ├── storage.go              # Interface `StorageProvider` (Put, Open, Delete, Stat)
│   │   └── local.go                # Implementasi disk lokal `./storage/uploads` + proteksi path traversal
│   └── response/
│       └── json.go                 # Helper response JSON standar (`Success`, `Paginated`, `Error`, `MapDomainError`)
├── migrations/                     # File SQL migrasi `golang-migrate` (*.up.sql / *.down.sql)
├── queries/                        # File SQL mentah untuk `sqlc` (per resource)
├── storage/
│   └── uploads/                    # Direktori file upload (di-gitignore, tidak di-mount sebagai static public)
├── web/                            # Frontend SPA (React + TypeScript + Vite + Tailwind)
│   ├── public/
│   ├── src/
│   │   ├── api/                    # Fetch/Axios client, interceptor JWT refresh token, endpoint functions
│   │   ├── components/
│   │   │   ├── ui/                 # Komponen dasar (Button, Badge, Modal, Table, Pagination, EmptyState)
│   │   │   ├── catalog/            # SearchBar, FilterSidebar, CatalogCard, BookmarkButton
│   │   │   └── pdf/                # PdfViewer.tsx (berbasis pdfjs-dist dengan kontrol Read-Only)
│   │   ├── features/
│   │   │   ├── auth/               # LoginPage, AuthContext
│   │   │   ├── home/               # HomePage (Global Search, Statistik, Koleksi Terbaru, Pengumuman)
│   │   │   ├── library/            # LibraryPage (Tab Buku/E-Book & Bahan Ajar), DetailPage
│   │   │   ├── journals/           # JournalsPage (Tab Internal PDF vs Eksternal URL/DOI), FormModal
│   │   │   ├── theses/             # ThesesPage, ThesisDetailPage (Read-Only badge)
│   │   │   ├── downloads/          # DownloadsPage (Template, Pedoman, Formulir, Kalender)
│   │   │   ├── bookmarks/          # BookmarksPage
│   │   │   └── admin/              # Dashboard CRUD User, Prodi, Matkul, Pengumuman
│   │   ├── layouts/                # MainLayout (Navbar 5 menu utama + Auth/Bookmark menu), AdminLayout
│   │   ├── types/                  # TypeScript interfaces yang selaras dengan API.md
│   │   ├── App.tsx                 # Definisi React Router & ProtectedRoute per role
│   │   └── main.tsx
│   ├── package.json
│   ├── tailwind.config.js
│   └── vite.config.ts
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── sqlc.yaml
└── .golangci.yml
```

---

## 2. Layering & Dependency Flow

Backend menerapkan arsitektur berlapis (*Layered Architecture*) dengan arah dependensi satu arah (*top-down*):

```text
[HTTP Request]
      │
      ▼
┌─────────────────────────────────────────┐
│  Middleware (CORS, RequestID, Auth/RBAC)│
└─────────────────────────────────────────┘
      │
      ▼
┌─────────────────────────────────────────┐
│  Handler Layer (internal/handler)       │  • Parse JSON / multipart form & query params
│                                         │  • Validasi format input (validator/v10)
│                                         │  • Panggil Service & mapping ke JSON response
└─────────────────────────────────────────┘
      │ memanggil interface/struct
      ▼
┌─────────────────────────────────────────┐
│  Service Layer (internal/service)       │  • Aturan bisnis (cek kepemilikan Dosen,
│                                         │    validasi PDF vs URL/DOI, flag read-only)
│                                         │  • Orkestrasi DB transaction & StorageProvider
└─────────────────────────────────────────┘
      │ memanggil
      ▼
┌─────────────────────────────────────────┐
│  Repository & Storage                   │  • Eksekusi query SQL type-safe via `sqlc`
│  (internal/repository & storage)        │  • Baca/tulis file ke disk/S3 secara aman
└─────────────────────────────────────────┘
```

### Aturan Ketat Antar-Layer
1. **Handler tidak boleh** menulis query SQL atau mengakses `storage` secara langsung. Handler hanya mengurus translasi HTTP <-> Domain DTO.
2. **Service tidak boleh** bergantung pada `net/http` (`http.Request` / `http.ResponseWriter`). Service menerima `context.Context` dan struct/primitive Go murni sehingga mudah diuji dengan *unit test*.
3. **Repository** mengembalikan `domain.ErrNotFound` (bukan `pgx.ErrNoRows` atau `sql.ErrNoRows`) agar layer di atasnya terisolasi dari detail driver database.
4. **Dependency Injection** dilakukan secara eksplisit di `cmd/api/main.go` tanpa container DI otomatis.

### Alur Frontend (`web/`)
- **API Client (`src/api/`)** menyisipkan `Authorization: Bearer <access_token>` pada setiap request dan secara otomatis memanggil `POST /auth/refresh` saat menerima `401` (jika refresh token masih valid).
- **React Query (`@tanstack/react-query`)** mengelola *cache* pencarian dan daftar katalog dengan *query key* berbasis parameter filter (`['library', { item_type, prodi_id, q, page }]`).

---

## 3. File Handling & Security Architecture

Keamanan berkas menjadi prioritas utama karena seluruh koleksi PDF disimpan di server dan arsip Skripsi memiliki mode *Read-Only*.

### 3.1 Validasi Upload & Batas Ukuran
1. **Batas Ukuran Request:** Handler upload membungkus `r.Body` dengan `http.MaxBytesReader(w, r.Body, maxBytes)` sebelum memanggil `r.ParseMultipartForm` (`25 MB` untuk Skripsi/E-Book, `15 MB` untuk Jurnal/Bahan Ajar/Pusat Unduhan). Jika berlebih, langsung kembalikan `413 Payload Too Large`.
2. **Inspeksi *Magic Bytes* (Bukan Sekadar Ekstensi):**
   - Server membaca 512 byte pertama dari file stream menggunakan `http.DetectContentType`.
   - Untuk PDF: wajib memiliki signature `%PDF-` (`application/pdf`).
   - Untuk dokumen Office (`.docx`, `.pptx`, `.xlsx` pada Bahan Ajar / Pusat Unduhan): `http.DetectContentType` mendeteksi container ZIP (`application/zip`). Server memverifikasi ekstensi yang diizinkan serta memeriksa header ZIP/OOXML (`[Content_Types].xml`) melalui `archive/zip` reader sebelum menyimpan.
   - File executable, script (`.html`, `.svg`, `.js`, `.sh`, `.exe`) ditolak dengan `400 Bad Request`.

### 3.2 Sanitasi Nama File & Pencegahan Path Traversal
1. **Nama File Fisik di Storage:** Nama file asli dari user **tidak pernah** digunakan sebagai path di disk. File disimpan dengan format terstruktur berbasis UUID:
   ```text
   storage/uploads/<resource_type>/<YYYY>/<MM>/<uuid>.<ext>
   ```
   Contoh: `storage/uploads/thesis/2026/12/9f8e7d6c-1234-4abc-9def-0123456789ab.pdf`
2. **Nama File Asli untuk Unduhan:** Nama asli disanitasi dengan `filepath.Base()`, menghapus karakter kontrol/non-ASCII berbahaya, lalu disimpan di kolom `original_filename` database untuk header `Content-Disposition`.
3. **Proteksi Path Traversal:** Di `internal/storage/local.go`, setiap operasi `Open` atau `Delete` menggabungkan `baseDir` dengan `relativePath`, memanggil `filepath.Clean()`, dan memastikan hasilnya diawali oleh `filepath.Abs(baseDir) + string(filepath.Separator)`. Jika tidak, operasi dibatalkan dengan error keamanan.

### 3.3 Penyajian PDF Stream Secara Aman
1. Direktori `./storage/uploads` **tidak pernah** di-ekspos melalui `http.FileServer` publik.
2. Seluruh pratinjau dan unduhan melewati `/api/v1/files/:type/:id/preview` dan `/download` yang dilindungi middleware `Authenticated`.
3. Pada `/preview`:
   - Server membuka file melalui `StorageProvider.Open()` yang mengembalikan `io.ReadSeeker`.
   - `http.ServeContent(w, r, safeFilename, modTime, fileSeeker)` digunakan agar Go menangani header `Range`, `Content-Range`, dan status `206 Partial Content` secara otomatis untuk `pdf.js`.
   - Header keamanan ditambahkan: `X-Content-Type-Options: nosniff` dan `Content-Security-Policy: default-src 'none'`.
4. Pada `/download`:
   - Mengecek aturan `thesis.is_downloadable == false && user.Role == "mahasiswa"` sebelum membaca file dari disk; jika melanggar, mengembalikan `403 Forbidden`.

---

## 4. Error Handling & Logging

### 4.1 Centralized Error Handling
Seluruh handler menggunakan helper terpusat `response.HandleError(w, r, err)` di `internal/response/json.go`:
- **Domain Error -> HTTP Status Mapping:**
  - `domain.ErrNotFound` -> `404 Not Found`
  - `domain.ErrUnauthorized` -> `401 Unauthorized`
  - `domain.ErrForbidden` / `domain.ErrReadOnlyRestricted` -> `403 Forbidden`
  - `domain.ErrConflict` -> `409 Conflict`
  - `domain.ErrValidation` / `domain.ErrUnprocessable` -> `422 Unprocessable Entity`
  - Error lainnya (DB/IO tak terduga) -> `500 Internal Server Error`
- **Masking Internal Error:** Untuk error `500`, detail teknis (seperti pesan error PostgreSQL atau stack trace) **hanya dicatat di log server** dan tidak pernah dikirim ke client; client hanya menerima pesan umum `"Terjadi kesalahan internal pada server."`.

### 4.2 Structured Logging (`log/slog`)
Aplikasi menggunakan `log/slog` standar library Go:
- **Format:** `slog.NewJSONHandler` di mode `production` dan `slog.NewTextHandler` di mode `development`.
- **Request Correlation:** Middleware `logger.go` membangkitkan `request_id` (UUID) untuk setiap request HTTP, menyimpannya ke `context.Context`, dan mencatat log akses ringkas setelah request selesai:
  ```json
  {
    "time": "2026-12-17T14:55:10+07:00",
    "level": "INFO",
    "msg": "http_request",
    "request_id": "7b2c3d4e-...",
    "method": "GET",
    "path": "/api/v1/search",
    "status": 200,
    "duration_ms": 18,
    "user_id": "8a1b2c3d-...",
    "role": "mahasiswa"
  }
  ```
- **Keamanan Log:** Password, JWT token, dan isi file biner dilarang keras dicatat di dalam log.
