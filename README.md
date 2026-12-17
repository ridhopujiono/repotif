# Repotif — Portal Repositori Akademik & Perpustakaan Digital

Portal repositori akademik dan perpustakaan digital berbasis web untuk pencarian, pratinjau PDF, dan pengelolaan koleksi kampus (Buku/E-Book, Bahan Ajar, Jurnal Internal & Eksternal, Arsip Skripsi, serta Pusat Unduhan).

## Arsitektur Singkat

- **Backend:** Go (`chi/v5`, `pgx/v5`, `sqlc`, `golang-migrate`, JWT dual-token + Argon2id)
- **Database:** PostgreSQL 16 (`pgcrypto`, `pg_trgm`, Full-Text Search `tsvector` + indeks `GIN`)
- **Frontend:** React + TypeScript + Vite + Tailwind CSS + TanStack Query + `pdfjs-dist`

---

## Cara Menjalankan Secara Lokal

### 1. Salin Konfigurasi Environment

```bash
cp .env.example .env
```

Sesuaikan nilai pada `.env` bila diperlukan (terutama `JWT_SECRET` untuk lingkungan non-lokal).

### 2. Jalankan PostgreSQL (`docker compose`)

```bash
docker compose up -d postgres
```

Pastikan container `repotif_postgres` berstatus `healthy` sebelum melanjutkan ke tahap migrasi.

### 3. Jalankan Migrasi & Seed Data

```bash
make migrate-up
make seed
```

Atau jalankan langsung tanpa `make`:

```bash
migrate -path ./migrations -database "postgres://repotif:repotif_dev_password@localhost:5432/repotif?sslmode=disable" up
go run ./cmd/seed
```

### 4. Jalankan Backend Go

```bash
make dev
# atau: go run ./cmd/api
```

Server API berjalan di `http://localhost:8080` (`/api/v1/health`).

### 5. Jalankan Frontend Vite

```bash
cd web
npm install
npm run dev
```

Aplikasi web berjalan di `http://localhost:5173`.

---

## Akun Default Seeder (`cmd/seed`)

Pengguna dapat login menggunakan **Email** ataupun **Identifier (NIM / NIDN / Kode Admin)**:

| Peran | Nama | Email | Identifier | Password |
| :--- | :--- | :--- | :--- | :--- |
| **Admin** | Administrator Repotif | `admin@repotif.ac.id` | `ADMIN001` | `AdminRepotif2026!` |
| **Dosen** | Dr. Hendra Wijaya, M.T. | `hendra.wijaya@repotif.ac.id` | `0011223344` | `DosenRepotif2026!` |
| **Mahasiswa** | Budi Santoso | `budi.santoso@repotif.ac.id` | `202210370311001` | `MahasiswaRepotif2026!` |

---

## Pengujian & Verifikasi

- **Backend (Go):**
  ```bash
  go test -race ./...
  go vet ./...
  golangci-lint run
  ```
- **Frontend (`web/`):**
  ```bash
  cd web && npx tsc --noEmit && npm run build
  ```
