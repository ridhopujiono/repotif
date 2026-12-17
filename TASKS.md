# Implementation Tasks & Roadmap (`TASKS.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Aturan Eksekusi:** Kerjakan secara berurutan per task (lihat `AGENTS.md`). Setiap task baru dapat ditandai selesai (`[x]`) setelah **Definition of Done (DoD)** terpenuhi.

---

## Phase 1: Project Setup & Infrastructure

- [x] **T1.1 — Inisialisasi Go Module & Struktur Direktori Backend**
  - Buat `go.mod`, struktur folder `cmd/api`, `internal/{config,domain,repository,service,handler,middleware,storage,response}`, `migrations/`, `queries/`, dan `storage/uploads/.gitkeep`.
  - **DoD:** `go mod tidy` berjalan tanpa error; `.gitignore` mengabaikan `storage/uploads/*` (kecuali `.gitkeep`), `.env`, dan binary build.
- [x] **T1.2 — Docker Compose & Konfigurasi Environment**
  - Buat `docker-compose.yml` (service `postgres:16-alpine` dengan volume persisten & healthcheck), `.env.example`, dan `internal/config/config.go`.
  - **DoD:** `docker compose up -d postgres` berhasil menyala dan sehat; aplikasi dapat membaca env config dengan validasi field wajib.
- [x] **T1.3 — Setup `Makefile`, `sqlc.yaml`, dan `.golangci.yml`**
  - Buat `Makefile` (`dev`, `build`, `test`, `lint`, `migrate-up`, `migrate-down`, `sqlc`), `sqlc.yaml` (engine `postgresql`, driver `pgx/v5`), dan `.golangci.yml` (mengaktifkan `govet`, `errcheck`, `staticcheck`, `gosec`).
  - **DoD:** `make lint` dan `sqlc version` / `migrate -version` terverifikasi berjalan di environment lokal.
- [x] **T1.4 — Bootstrap HTTP Server, Logger & Response Helper**
  - Implementasikan `cmd/api/main.go` (koneksi `pgxpool`, graceful shutdown), `internal/domain/errors.go`, `internal/response/json.go`, dan `internal/middleware/{logger,recover,cors}.go`, serta endpoint `GET /api/v1/health`.
  - **DoD:** Server menyala, `GET /api/v1/health` mengembalikan `200 OK` dengan format JSON standar, dan log akses tercatat via `log/slog`.
- [x] **T1.5 — Inisialisasi Frontend (`web/`)**
  - Inisialisasi proyek React + TypeScript + Vite di `web/`, pasang Tailwind CSS, `react-router-dom`, `@tanstack/react-query`, dan `pdfjs-dist` (atau `react-pdf`).
  - **DoD:** `cd web && npx tsc --noEmit && npm run build` lulus tanpa error; dev server Vite berjalan normal.

---

## Phase 2: Database & Core Auth

- [x] **T2.1 — Migrasi Skema Database Lengkap (`golang-migrate`)**
  - Buat file migrasi `000001_init_schema.up.sql` & `.down.sql` sesuai `DATABASE.md`: ekstensi `pgcrypto` & `pg_trgm`, tabel `prodi`, `courses`, `users`, `refresh_tokens`, `announcements`, `library_items`, `journals`, `theses`, `downloads`, `bookmarks`, serta kolom `search_vector` + indeks `GIN`.
  - **DoD:** `make migrate-up` dan `make migrate-down` berjalan mulus dan idempoten tanpa error SQL.
- [x] **T2.2 — Seed Data Awal (Admin, Prodi, Mata Kuliah Contoh)**
  - Buat script/command seeder (atau migrasi seed terpisah) untuk akun Admin default, beberapa Prodi, dan Mata Kuliah awal agar sistem siap diuji.
  - **DoD:** Admin dapat dibuat dengan password ter-hash `Argon2id` dan data Prodi tersedia di `GET /api/v1/prodi`.
- [x] **T2.3 — Implementasi `StorageProvider` Lokal & Keamanan Path**
  - Implementasikan `internal/storage/storage.go` dan `internal/storage/local.go` (`Put`, `Open`, `Delete`, `Stat`) dengan penamaan UUID terstruktur (`<type>/<YYYY>/<MM>/<uuid>.<ext>`) dan validasi anti *path traversal*.
  - **DoD:** Unit test `local_test.go` membuktikan operasi simpan/baca/hapus bekerja dan percobaan `../` ditolak dengan error.
- [x] **T2.4 — Query `sqlc` & Service Autentikasi (JWT + Refresh Token)**
  - Buat `queries/users.sql` dan `queries/auth.sql`, jalankan `sqlc generate`, lalu implementasikan `auth_service.go` (verifikasi `Argon2id`, issue JWT Access Token 15 menit + Refresh Token 7 hari dengan token rotation & revocation).
  - **DoD:** Login, refresh token, logout, ambil profil `/auth/me`, dan ganti password berfungsi serta teruji dengan unit/integration test.
- [x] **T2.5 — Middleware RBAC & Handler Auth + Admin Master Data**
  - Implementasikan middleware `OptionalAuth`, `Authenticated`, `DosenOrAdmin`, `AdminOnly` di `internal/middleware/auth.go`, `auth_handler.go`, serta CRUD `/prodi`, `/courses`, `/announcements`, dan `/users` di `admin_handler.go`.
  - **DoD:** Role `mahasiswa` mendapat `403 Forbidden` saat mengakses endpoint `AdminOnly` atau `DosenOrAdmin`; seluruh endpoint master data berjalan.

---

## Phase 3: Backend Core Modules

- [x] **T3.1 — Modul Perpustakaan & Bahan Ajar (`/library`)**
  - Buat `queries/library.sql`, `sqlc generate`, service & handler untuk `GET /library` (filter `item_type`, `prodi_id`, `course_id`, `year`, `has_ebook`, `q`), `GET /library/:id`, `POST/PUT/DELETE /library`.
  - Terapkan validasi kepemilikan: `dosen` hanya boleh upload/edit/hapus `teaching_material` miliknya; `admin` boleh mengelola `book` & `teaching_material`.
  - **DoD:** Upload PDF/DOCX/PPTX (maks 15 MB untuk bahan ajar, 25 MB untuk e-book) tervalidasi *magic bytes*, buku fisik tanpa file tetap dapat disimpan dengan `shelf_location`.
- [x] **T3.2 — Modul Jurnal Internal & Eksternal (`/journals`)**
  - Buat `queries/journals.sql`, `sqlc generate`, service & handler untuk `GET /journals` (filter `journal_type=internal_student|external`, `prodi_id`, `year`, `q`), `GET /journals/:id`, `POST/PUT/DELETE /journals`, dan `POST /journals/:id/external-click`.
  - **DoD:** Validasi bisnis menolak `internal_student` tanpa file PDF (`422`) dan menolak `external` tanpa URL/DOI valid (`422`); `dosen` hanya bisa ubah/hapus miliknya.
- [x] **T3.3 — Modul Skripsi (`/theses`)**
  - Buat `queries/theses.sql`, `sqlc generate`, service & handler untuk `GET /theses` (filter `prodi_id`, `graduation_year`, `q`), `GET /theses/:id`, dan `POST/PUT/DELETE /theses` (`AdminOnly`).
  - **DoD:** Hanya `admin` yang dapat CRUD skripsi (maks 25 MB PDF); metadata pembimbing 1 & 2, NIM, tahun lulus, dan flag `is_downloadable` tersimpan akurat.
- [x] **T3.4 — Modul Pusat Unduhan (`/downloads`) & Bookmarks (`/bookmarks`)**
  - Buat `queries/downloads.sql` dan `queries/bookmarks.sql`, `sqlc generate`, serta service & handler untuk `/downloads` (filter kategori `template|guideline|form|calendar`, `AdminOnly` mutasi) dan `/bookmarks` (`Authenticated`).
  - **DoD:** CRUD pusat unduhan berjalan; user login dapat menambah, melihat daftar, dan menghapus bookmark miliknya tanpa duplikasi (`409 Conflict` jika sudah ada).
- [x] **T3.5 — Global Search & Beranda (`/home`, `/search`)**
  - Buat `queries/search.sql` yang menggabungkan pencarian lintas tabel menggunakan PostgreSQL Full-Text Search (`tsvector` + `plainto_tsquery` + `ts_rank`) dan filter `type`, `prodi_id`, `year`, serta statistik ringkas untuk `/home`.
  - **DoD:** `GET /api/v1/search?q=...` mengembalikan hasil relevan dengan pagination `meta` dan waktu eksekusi kueri `< 200 ms` pada data uji.
- [x] **T3.6 — File Streaming & Protected Download (`/files/:type/:id/preview` & `/download`)**
  - Implementasikan `file_service.go` dan `file_handler.go` menggunakan `http.ServeContent` untuk streaming `Range` (`206 Partial Content`).
  - Terapkan increment `view_count` hanya pada request awal (`Range` kosong atau `bytes=0-`), atomic increment `download_count` pada `/download`, dan penolakan `403 READ_ONLY_RESTRICTED` bagi `mahasiswa` jika `thesis.is_downloadable == false`.
  - **DoD:** Pratinjau PDF bekerja dengan `Range` requests, skripsi *Read-Only* gagal diunduh oleh `mahasiswa` (`403`) namun tetap bisa dipratinjau (`200`/`206`), dan bisa diunduh oleh `dosen`/`admin`.

---

## Phase 4: Frontend Foundation & Design System

- [x] **T4.1 — Setup Design Tokens & Tipografi (`DESIGN.md`)**
  - Konfigurasikan palet warna (*warm off-white*, *slate/ink*, satu warna aksen akademik), pasangan font (editorial serif, UI sans-serif, monospace untuk NIM/DOI/tahun/rak), serta token spacing/radius di `tailwind.config.js` dan CSS dasar (termasuk `cursor: pointer` pada elemen interaktif dan focus ring yang jelas).
  - **DoD:** Seluruh token warna, font, dan kontras WCAG AA terdefinisi di konfigurasi Tailwind dan terverifikasi pada build Vite.
- [x] **T4.2 — API Client, Auth Context & Token Refresh Interceptor**
  - Buat HTTP client di `web/src/api/` yang menyisipkan `Bearer` token, otomatis memperbarui token via `/auth/refresh` saat `401`, dan membersihkan sesi jika refresh gagal.
  - **DoD:** Sesi login bertahan saat refresh halaman, token otomatis diperbarui tanpa memutus aksi user, dan logout membersihkan state.
- [x] **T4.3 — Layout Utama (Navbar 5 Menu) & Komponen UI Dasar**
  - Bangun `MainLayout.tsx` dengan maksimal 5 menu utama (`Beranda`, `Perpustakaan & Bahan Ajar`, `Jurnal`, `Skripsi`, `Pusat Unduhan`) plus menu akun/Bookmark dan drawer mobile responsif (target sentuh `>= 44px`).
  - Bangun komponen dasar (`EmptyState`, `LoadingState`, `ErrorState`, `Pagination`, `Badge`, `Modal` yang bisa ditutup dengan `Escape`).
  - **DoD:** Tidak ada link mati di navbar, tidak ada horizontal overflow di mobile (`375px`), dan navigasi keyboard (`Tab`, `Enter`, `Escape`) berfungsi.
- [x] **T4.4 — Halaman Autentikasi (`/login`) & Ganti Password**
  - Buat halaman Login menggunakan identifier (Email / NIM / NIDN) dan password, lengkap dengan validasi form, pesan error jelas dari API, serta modal/halaman ganti password di profil user.
  - **DoD:** Mahasiswa, Dosen, dan Admin dapat login dan diarahkan sesuai role dengan feedback error yang akurat saat kredensial salah.

---

## Phase 5: Frontend Katalog & Dashboard

- [x] **T5.1 — Halaman Beranda (`/`) & Global Search**
  - Implementasikan search bar global terpusat yang langsung menavigasi/memfilter hasil lintas katalog, statistik ringkas asli dari `/home`, daftar koleksi terbaru, dan panel pengumuman singkat.
  - **DoD:** Seluruh angka statistik berasal dari API nyata (tidak ada angka hardcode), pencarian global langsung menampilkan hasil yang dapat diklik ke halaman detail.
- [x] **T5.2 — Halaman Perpustakaan & Bahan Ajar (`/perpustakaan`) + Detail**
  - Implementasikan tab/filter pemisah antara **Buku & E-Book** (menampilkan info lokasi rak fisik) dan **Bahan Ajar** (filter Prodi, Mata Kuliah, Semester), serta halaman detail dengan tombol Bookmark dan akses PDF/unduh.
  - **DoD:** Filter dan pencarian memperbarui daftar secara nyata; empty/loading/error state tampil informatif dalam Bahasa Indonesia.
- [x] **T5.3 — Halaman Jurnal (`/jurnal`) & Skripsi (`/skripsi`) + Detail**
  - Di `/jurnal`: tab/filter **Jurnal Mahasiswa (Internal)** vs **Jurnal Eksternal**, tombol pratinjau/unduh untuk internal, dan tombol buka tautan eksternal/DOI (`rel="noopener noreferrer"` + catat klik) untuk eksternal.
  - Di `/skripsi`: daftar terstruktur dengan filter Tahun Lulus & Prodi, halaman detail menampilkan pembimbing 1 & 2, NIM, dan indikator status *Read-Only*.
  - **DoD:** Daftar terstruktur mudah dipindai, filter tahun & prodi bekerja akurat, dan badge *Read-Only* tampil jelas pada skripsi terkunci.
- [x] **T5.4 — Halaman Pusat Unduhan (`/unduhan`) & Bookmark Saya (`/bookmark`)**
  - Implementasikan daftar Pusat Unduhan dengan filter kategori (`Template`, `Pedoman`, `Formulir`, `Kalender`), ukuran file, serta halaman `/bookmark` untuk mengelola koleksi tersimpan user.
  - **DoD:** User login dapat menambah/menghapus bookmark dari halaman detail maupun halaman `/bookmark`, serta mengunduh dokumen pusat unduhan.
- [x] **T5.5 — Embedded PDF Viewer (`pdfjs-dist`)**
  - Bangun `PdfViewer.tsx` terintegrasi yang memuat stream dari `/api/v1/files/:type/:id/preview` dengan navigasi halaman dan zoom.
  - Sembunyikan tombol download di UI viewer apabila dokumen adalah Skripsi *Read-Only* dan user adalah `mahasiswa` (atau arahkan user Guest ke halaman login saat mencoba membuka pratinjau).
  - **DoD:** PDF multi-halaman ter-render lancar via range request; mode *Read-Only* tidak menampilkan tombol unduh di toolbar viewer.
- [x] **T5.6 — Dashboard & Form Manajemen Dosen & Admin**
  - Untuk **Dosen**: form upload & edit Bahan Ajar dan submit Jurnal (form dinamis: upload PDF untuk Internal vs input URL/DOI untuk Eksternal) serta daftar koleksi miliknya.
  - Untuk **Admin**: dashboard manajemen penuh Katalog (Buku, Bahan Ajar, Jurnal, Skripsi dengan toggle `is_downloadable`, Pusat Unduhan), Master Data (Prodi, Mata Kuliah, Pengumuman), dan Manajemen User.
  - **DoD:** Seluruh operasi CRUD dari UI tersinkronisasi dengan database (React Query invalidation), validasi ukuran file (`15 MB` / `25 MB`) tampil sebelum upload.

---

## Phase 6: Testing, Polishing & Security Check

- [x] **T6.1 — Automated Testing Backend (Unit & Integration Tests)**
  - Tulis test di Go untuk service auth, validasi upload file (*magic bytes* & batas ukuran), proteksi path traversal, pencarian katalog, serta RBAC handler.
  - **DoD:** `go test ./...`, `go vet ./...`, dan `golangci-lint run` lulus 100% tanpa warning/error.
- [x] **T6.2 — Uji Matriks Hak Akses & Skenario End-to-End**
  - Uji seluruh skenario di `PRD.md` secara end-to-end:
    - Guest hanya melihat metadata & diarahkan login saat klik pratinjau/unduh.
    - Mahasiswa mendapat `403` saat mencoba hit `/files/thesis/:id/download` pada skripsi *Read-Only*.
    - Dosen hanya bisa edit/hapus Bahan Ajar & Jurnal miliknya sendiri (ditolak `403` saat mencoba edit milik dosen lain).
    - Admin dapat mengelola seluruh resource dan toggle status aktif user.
  - **DoD:** Seluruh skenario RBAC terverifikasi sesuai matriks pada `PRD.md`.
- [x] **T6.3 — Audit Visual Anti-Slop & Build Check Frontend**
  - Jalankan Delivery Gate `antislop` terhadap seluruh halaman `web/`: cek kontras WCAG AA, navigasi keyboard (`Tab`, `Enter`, `Escape`), responsivitas mobile (`375px` s.d. desktop), ketiadaan *em dash* (`—`), ketiadaan *placebo controls*, dan kelengkapan Empty/Loading/Error states.
  - **DoD:** `cd web && npx tsc --noEmit && npm run build` lulus tanpa error, dan seluruh item Delivery Gate `antislop` berstatus PASS.
