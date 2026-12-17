# Technology Stack Specification (`TECH_STACK.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Prinsip Utama:** Idiomatis, *type-safe*, ringan, mudah dipelihara, dan minim *magic* abstraksi.

---

## 1. Backend (Go / Golang)

| Komponen | Teknologi / Library | Versi Target | Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **Bahasa & Runtime** | **Go (Golang)** | `1.24+` | Performa tinggi, kompilasi statis ke satu binary, konkurensi ringan (*goroutines*) untuk melayani streaming PDF ratusan pengguna bersamaan, serta standard library HTTP yang matang. |
| **HTTP Router** | **`github.com/go-chi/chi/v5`** | `v5.2+` | Sepenuhnya kompatibel dengan `net/http` standar Go (tidak mengunci ke signature framework tertentu), sangat ringan, mendukung *middleware chaining* per route group (Publik, Mahasiswa, Dosen, Admin), dan idiomatis. |
| **Autentikasi (JWT)** | **`github.com/golang-jwt/jwt/v5`** | `v5.2+` | Library JWT standar di ekosistem Go. Menggunakan mekanisme **Dual Token**: **Access Token** berumur pendek (`15 menit`) dan **Refresh Token** (`7 hari`) yang disimpan hash-nya di database untuk mendukung *token rotation* dan *revocation* saat logout. |
| **Password Hashing** | **`golang.org/x/crypto/argon2`** (`Argon2id`) | Latest | Rekomendasi utama OWASP untuk hashing password modern; tahan terhadap serangan GPU/ASIC dibandingkan bcrypt standar. |
| **Validasi Request** | **`github.com/go-playground/validator/v10`** | `v10+` | Validasi struct berbasis tag yang cepat dan terstandar untuk memvalidasi input metadata katalog, URL/DOI jurnal, dan payload JSON. |
| **Logging** | **`log/slog`** (Standard Library) | Built-in | Logging terstruktur (JSON di production, text di development) tanpa dependensi eksternal tambahan. |
| **Konfigurasi Env** | **`github.com/caarlos0/env/v11`** + `godotenv` | `v11+` | Parsing environment variable langsung ke struct Go dengan validasi wajib (*required*) dan nilai default yang jelas. |
| **UUID Generator** | **`github.com/google/uuid`** | `v1.6+` | Pembuatan ID unik dan penamaan file aman di storage untuk mencegah *path traversal* dan tabrakan nama file. |

---

## 2. Database & Storage

| Komponen | Teknologi / Library | Versi Target | Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **RDBMS Utama** | **PostgreSQL** | `16` atau `17` | Stabil, mendukung transaksi ACID penuh, serta memiliki fitur **Full-Text Search (FTS)** bawaan (`tsvector`, `tsquery`, `GIN index`) dan ekstensi **`pg_trgm`** untuk pencarian parsial/typo-tolerant di bawah `200 ms` tanpa perlu infrastruktur search engine terpisah (seperti Elasticsearch). |
| **PostgreSQL Driver** | **`github.com/jackc/pgx/v5`** | `v5.7+` | Driver PostgreSQL tercepat dan paling lengkap untuk Go, mendukung *connection pooling* (`pgxpool`) dan tipe data native PostgreSQL. |
| **Query Layer** | **`sqlc`** | `v1.27+` | **Dipilih menggantikan GORM.** `sqlc` mengompilasi query SQL mentah menjadi kode Go yang 100% *type-safe* saat *compile-time*. Tidak ada overhead refleksi runtime, sangat bersih untuk query kompleks seperti PostgreSQL Full-Text Search (`ts_rank`, filter multi-atribut), dan menjaga SQL tetap transparan. |
| **Migration Tool** | **`golang-migrate/migrate/v4`** | `v4.18+` | Standar industri di Go untuk migrasi skema berbasis file SQL murni (`*.up.sql` / `*.down.sql`), dapat dijalankan via CLI maupun di-*embed* ke binary aplikasi. |
| **File Storage** | **Local Filesystem (`./storage/uploads`)** + **Storage Interface** | — | Untuk v1, file PDF/dokumen disimpan di direktori lokal di luar folder web publik. Akses dibungkus di balik interface Go (`StorageProvider`: `Put`, `Open`, `Delete`, `Stat`) sehingga migrasi ke **MinIO / Amazon S3** (`aws-sdk-go-v2`) di masa depan cukup mengganti implementasi adapter tanpa mengubah logic bisnis. |
| **PDF Streaming** | `http.ServeContent` (Stdlib) | Built-in | Mendukung otomatis *HTTP Range Requests* (`Accept-Ranges: bytes`, status `206 Partial Content`) sehingga PDF viewer dapat memuat halaman besar secara bertahap tanpa mengunduh seluruh file terlebih dahulu. |

---

## 3. Frontend (SPA / Web Client)

| Komponen | Teknologi / Library | Versi Target | Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **Core Framework** | **React** + **TypeScript** | `React 19` / `TS 5.x` | Ekosistem komponen UI yang matang, *type safety* penuh antara payload API dan komponen tampilan, serta produktivitas tinggi untuk halaman katalog dan dashboard admin. |
| **Build Tool** | **Vite** | `6.x` | *Hot Module Replacement (HMR)* instan saat development dan *bundle* produksi yang optimal dan cepat. |
| **Styling** | **Tailwind CSS** | `v4.x` (atau `v3.4+`) | Memudahkan pembuatan tata letak katalog yang responsif (desktop hingga mobile), konsisten, dan ringan tanpa CSS bloat. |
| **Routing** | **`react-router-dom`** | `v7` (atau `v6.x`) | Navigasi client-side untuk 5 menu utama, halaman detail, halaman pratinjau PDF, bookmark, dan rute terproteksi berbasis role. |
| **Server State & Cache** | **`@tanstack/react-query`** | `v5.x` | Mengelola *caching* hasil pencarian katalog, *debounced search*, *pagination*, dan invalidasi data otomatis setelah Admin/Dosen mengunggah atau mengedit koleksi. |
| **PDF Viewer** | **`pdfjs-dist`** / **`react-pdf`** | `pdfjs-dist 4.x` / `react-pdf 9.x` | Memungkinkan rendering PDF berbasis canvas/text-layer di browser dengan **kontrol UI kustom**—krusial untuk menyembunyikan tombol download/print pada arsip **Skripsi Read-Only** dan mendukung *range request* streaming. |
| **Ikon** | **`lucide-react`** | Latest | Set ikon ringan, konsisten, dan *tree-shakeable*. |

---

## 4. DevOps, Linting & Tooling

| Komponen | Teknologi / Library | Versi Target | Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **Containerization** | **Docker** & **Docker Compose** | Compose `v2` | Menjalankan PostgreSQL (dan opsional aplikasi Go + frontend build) secara konsisten di mesin developer maupun server deployment dengan satu perintah. |
| **Go Linter** | **`golangci-lint`** | `v1.62+` | Agregasi linter standar Go (`govet`, `errcheck`, `staticcheck`, `revive`, `gosec`) untuk menjaga kualitas, keamanan, dan konsistensi gaya kode Go. |
| **Task Automation** | **`Makefile`** | GNU Make | Menyatukan perintah harian developer (`make dev`, `make test`, `make lint`, `make sqlc`, `make migrate-up`, `make build`) agar tim tidak perlu menghafal flag panjang. |
| **Live Reload (Dev)** | **`air`** (`cosmtrek/air`) *(opsional)* | Latest | Mempercepat siklus development backend Go dengan *auto-rebuild* saat file `.go` berubah. |

---

## 5. Ringkasan Arsitektur Teknis Singkat

```text
[Browser: React + Vite + Tailwind + pdf.js]
        │
        │ HTTPS / REST JSON + Bearer JWT + Range Requests
        ▼
[Go Backend: chi/v5 + Auth/RBAC Middleware]
        ├──► [sqlc + pgx/v5] ──────► [PostgreSQL 16/17 (FTS + GIN)]
        └──► [Storage Interface] ──► [./storage/uploads (Siap S3/MinIO)]
```

### Catatan Keputusan Penting
1. **Mengapa `sqlc` dan bukan GORM?** Aplikasi katalog ini sangat bergantung pada kecepatan pencarian teks (`tsvector`, `plainto_tsquery`, `ts_rank`) dan filter multi-tabel. `sqlc` memberikan kontrol SQL penuh dengan keamanan tipe data Go tanpa penalti performa ORM.
2. **Mengapa `chi` dan bukan Echo/Gin?** `chi` berpegang teguh pada interface `http.Handler` bawaan Go, membuat middleware autentikasi, *streaming file* dengan `http.ServeContent`, dan pengujian (`httptest`) menjadi sangat bersih dan idiomatis.
3. **Mengapa Storage Interface sejak awal?** Meskipun fase awal menggunakan disk lokal (`./storage/uploads`), abstraksi interface memastikan transisi ke MinIO/S3 di masa depan tidak memerlukan perubahan pada handler maupun service.
