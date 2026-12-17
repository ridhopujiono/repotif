# Agent Rules & Engineering Guardrails (`AGENTS.md`)
## Portal Repositori Akademik & Perpustakaan Digital

Dokumen ini adalah aturan main (*system rules*) wajib bagi setiap agen AI maupun kontributor yang bekerja di repositori ini.

---

## 1. Project Context & Source of Truth

Sebelum menulis atau mengubah kode apa pun, agen **wajib** membaca dan menyelaraskan implementasi dengan dokumen spesifikasi berikut sebagai *Single Source of Truth*:

1. `PRD.md` — Kebutuhan fungsional, matriks hak akses (Admin, Dosen, Mahasiswa, Guest), aturan Read-Only Skripsi, serta batasan *Out of Scope*.
2. `TECH_STACK.md` — Pilihan library, driver, dan tooling resmi (`chi/v5`, `sqlc`, `pgx/v5`, `golang-migrate`, React + Vite + Tailwind + `pdfjs-dist`).
3. `DATABASE.md` — Skema tabel, relasi, indeks Full-Text Search, dan migrasi.
4. `API.md` — Kontrak endpoint `/api/v1`, format JSON standar, HTTP status codes, dan logika `/files/:type/:id/preview` & `/download`.
5. `ARCHITECTURE.md` — Struktur direktori, pemisahan layer (`Handler -> Service -> Repository`), keamanan upload file, dan pola logging/error.
6. `DESIGN.md` — Arah estetika, sistem warna, tipografi, tata letak, dan aturan visual bebas *AI slop*.
7. `TASKS.md` — Urutan pengerjaan tugas secara atomik.

**Aturan Sinkronisasi:** Jika ada perubahan yang memengaruhi kontrak API, skema database, atau aturan bisnis, perbarui dokumen spesifikasi terkait terlebih dahulu atau catat alasannya secara eksplisit sebelum mengubah kode.

---

## 2. Go Coding Standards

1. **Idiomatic Go & Error Handling:**
   - **Dilarang keras** mengabaikan error menggunakan blank identifier `_` (termasuk pada `Close()`, `Write()`, `Remove()`, atau parsing). Tangani atau log error secara eksplisit.
   - Bungkus error dengan konteks menggunakan `fmt.Errorf("nama_operasi: %w", err)` agar *error chain* (`errors.Is` / `errors.As`) tetap berfungsi.
   - Gunakan *sentinel errors* dari `internal/domain/errors.go` (`ErrNotFound`, `ErrForbidden`, `ErrReadOnlyRestricted`, `ErrConflict`, `ErrValidation`) di layer Repository dan Service.
2. **Context Propagation:**
   - Seluruh fungsi pada layer `Service`, `Repository`, dan `Storage` wajib menerima `ctx context.Context` sebagai parameter pertama dan meneruskannya ke `pgx` / `sqlc` / operasi I/O.
3. **Pemisahan Layer (*Strict Layering*):**
   - **Dilarang** menaruh logika bisnis, pengecekan kepemilikan kompleks, atau query SQL di dalam `internal/handler`. Handler hanya mem-parsing request, memanggil Service, dan mengembalikan JSON via `internal/response`.
   - Layer `Service` tidak boleh mengimpor `net/http`.
   - Jangan mengedit file di dalam `internal/repository/db/` secara manual; file tersebut di-generate oleh `sqlc generate` dari folder `queries/`.
4. **Keamanan & File Handling:**
   - Seluruh upload wajib dibatasi dengan `http.MaxBytesReader` (`25 MB` Skripsi/E-Book, `15 MB` lainnya) dan divalidasi *magic bytes*-nya di server.
   - Direktori `./storage/uploads` **tidak boleh** di-mount sebagai static file server publik. Semua akses file wajib melewati middleware `Authenticated` dan pengecekan `is_downloadable` pada `/files/:type/:id/*`.
   - Jangan pernah mencatat password, JWT token, atau refresh token di `log/slog`.

---

## 3. Frontend & Anti-Slop Guardrails

1. **Wajib Ikuti `DESIGN.md` & Plugin `anti-slop`:**
   - Untuk setiap pekerjaan UI, halaman web, komponen, maupun copywriting antarmuka di `web/`, agen wajib membaca `DESIGN.md` sebagai arah desain dan menerapkan aturan filter **`antislop`** (`antislop` core, `antislop-ui`, `antislop-copywriting`, `antislop-human`, `antislop-layoutmobile`).
   - Dilarang menghasilkan *AI slop*: tidak ada gradien ungu-biru generik, tidak ada *shadow* berlebihan, tidak ada *capsule badge* dekoratif tanpa fungsi, tidak ada ikon dekoratif yang tidak relevan, dan **dilarang** menggunakan karakter *em dash* (`—`) pada teks UI.
2. **Kelengkapan State & Aksesibilitas:**
   - Setiap komponen penampil data wajib memiliki **Empty State**, **Loading State**, dan **Error State** yang jelas dan informatif dalam Bahasa Indonesia.
   - Setiap elemen interaktif harus dapat diakses via keyboard (`Tab`, `Enter`, `Escape`), memiliki *focus indicator* yang terlihat, memenuhi kontras WCAG AA, dan memiliki target sentuh minimal `44px` di mobile.
   - **Dilarang** membuat *placebo controls* (tombol/filter/search yang tidak benar-benar bekerja) atau data/statistik palsu.

---

## 4. Verification & Guardrails

Agen **tidak boleh** menyatakan tugas selesai sebelum seluruh pemeriksaan berikut dijalankan setelah edit terakhir dan lulus tanpa error:

- **Backend (Go):**
  ```bash
  go test ./...
  go vet ./...
  golangci-lint run
  ```
- **Frontend (`web/`):**
  ```bash
  cd web && npx tsc --noEmit && npm run build
  ```
- **Aturan Kejujuran Verifikasi:** Laporkan hanya hasil perintah yang benar-benar dijalankan dan diamati di sesi aktif. Jika sebuah tool/command belum dijalankan atau gagal, nyatakan secara jujur apa yang belum lolos.

---

## 5. Workflow Rules

1. **Eksekusi Atomik per Task:** Kerjakan implementasi secara bertahap dan atomik sesuai urutan pada `TASKS.md`. Jangan melompati dependensi antar-task (misalnya membuat handler sebelum migrasi DB dan query `sqlc` siap).
2. **Aturan Migrasi Database:**
   - **Dilarang** mengubah struktur tabel secara manual langsung di database atau mengedit file migrasi lama yang sudah berjalan.
   - Setiap perubahan skema wajib dibuat sebagai pasangan file migrasi baru (`migrations/0000XX_nama.up.sql` dan `.down.sql`), lalu jalankan `sqlc generate` jika query berubah.
3. **Kesesuaian Lingkup (*Out of Scope*):** Jangan menambahkan fitur di luar `PRD.md` (seperti sistem peminjaman/sirkulasi buku fisik, perhitungan denda, atau *approval workflow* berjenjang) tanpa persetujuan eksplisit pengguna.
