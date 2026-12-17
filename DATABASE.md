# Database Schema Specification (`DATABASE.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**RDBMS:** PostgreSQL 16 / 17  
**Migration Tool:** `golang-migrate/migrate/v4` (`migrations/000001_init_schema.up.sql`)

---

## 1. Ekstensi PostgreSQL & Tipe Enum

Migrasi awal wajib mengaktifkan ekstensi berikut:
- `pgcrypto`: untuk pembangkitan UUID (`gen_random_uuid()`).
- `pg_trgm`: untuk mendukung pencarian parsial/trigram (*fuzzy/substring*) pada judul, penulis, NIM, dan DOI.

### Custom ENUM Types
```sql
CREATE TYPE user_role AS ENUM ('admin', 'dosen', 'mahasiswa');
CREATE TYPE library_item_type AS ENUM ('book', 'teaching_material');
CREATE TYPE journal_type AS ENUM ('internal_student', 'external');
CREATE TYPE download_category AS ENUM ('template', 'guideline', 'form', 'calendar');
CREATE TYPE catalog_resource_type AS ENUM ('library', 'journal', 'thesis', 'download');
```

---

## 2. Entity-Relationship Overview

```text
prodi (1) ──────< (N) courses
prodi (1) ──────< (N) users
prodi (1) ──────< (N) library_items
prodi (1) ──────< (N) journals
prodi (1) ──────< (N) theses

courses (1) ────< (N) library_items (khusus teaching_material)

users (1) ──────< (N) refresh_tokens
users (1) ──────< (N) bookmarks
users (1) ──────< (N) [library_items, journals, theses, downloads, announcements] (created_by)
```

---

## 3. Definisi Tabel Lengkap

### 3.1 `prodi` (Program Studi)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik prodi |
| `code` | `VARCHAR(20)` | `NOT NULL UNIQUE` | Kode prodi (misal: `TI`, `SI`) |
| `name` | `VARCHAR(150)` | `NOT NULL UNIQUE` | Nama program studi |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.2 `courses` (Mata Kuliah)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik mata kuliah |
| `prodi_id` | `UUID` | `NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT` | Relasi ke Prodi |
| `code` | `VARCHAR(30)` | `NOT NULL UNIQUE` | Kode mata kuliah (misal: `IF204`) |
| `name` | `VARCHAR(200)` | `NOT NULL` | Nama mata kuliah |
| `semester` | `SMALLINT` | `NOT NULL CHECK (semester BETWEEN 1 AND 14)` | Semester perkuliahan |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.3 `users` (Akun Pengguna)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik user |
| `name` | `VARCHAR(150)` | `NOT NULL` | Nama lengkap |
| `email` | `VARCHAR(255)` | `NOT NULL UNIQUE` | Email kampus (login) |
| `identifier` | `VARCHAR(50)` | `NOT NULL UNIQUE` | NIM / NIDN / NIP (login) |
| `password_hash` | `TEXT` | `NOT NULL` | Hash password `Argon2id` |
| `role` | `user_role` | `NOT NULL` | `admin`, `dosen`, atau `mahasiswa` |
| `prodi_id` | `UUID` | `NULL REFERENCES prodi(id) ON DELETE SET NULL` | Prodi asal (opsional untuk Admin) |
| `is_active` | `BOOLEAN` | `NOT NULL DEFAULT TRUE` | Status aktif akun |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.4 `refresh_tokens`
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID token |
| `user_id` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` | Pemilik token |
| `token_hash` | `VARCHAR(64)` | `NOT NULL UNIQUE` | SHA-256 hash dari refresh token |
| `expires_at` | `TIMESTAMPTZ` | `NOT NULL` | Batas waktu berlaku (`7 hari`) |
| `revoked_at` | `TIMESTAMPTZ` | `NULL` | Diisi saat logout / token rotation |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |

### 3.5 `announcements` (Pengumuman Beranda)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID pengumuman |
| `title` | `VARCHAR(255)` | `NOT NULL` | Judul pengumuman |
| `content` | `TEXT` | `NOT NULL` | Isi pengumuman singkat |
| `is_published` | `BOOLEAN` | `NOT NULL DEFAULT TRUE` | Status tayang di Beranda |
| `created_by` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Admin pembuat |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.6 `library_items` (Perpustakaan & Bahan Ajar)
Menyimpan koleksi **Buku/E-Book** (`book`) dan **Bahan Ajar** (`teaching_material`).
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik koleksi |
| `item_type` | `library_item_type` | `NOT NULL` | `book` atau `teaching_material` |
| `title` | `VARCHAR(300)` | `NOT NULL` | Judul buku / materi |
| `author_name` | `VARCHAR(255)` | `NOT NULL` | Penulis buku atau dosen pengampu |
| `publisher` | `VARCHAR(200)` | `NULL` | Penerbit (khusus `book`) |
| `isbn` | `VARCHAR(30)` | `NULL` | ISBN buku (opsional) |
| `prodi_id` | `UUID` | `NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT` | Program studi terkait |
| `course_id` | `UUID` | `NULL REFERENCES courses(id) ON DELETE SET NULL` | Mata kuliah (wajib untuk `teaching_material`) |
| `year` | `SMALLINT` | `NOT NULL` | Tahun terbit / ajaran |
| `semester` | `SMALLINT` | `NULL` | Semester (khusus `teaching_material`) |
| `description` | `TEXT` | `NOT NULL DEFAULT ''` | Deskripsi / ringkasan materi |
| `shelf_location` | `VARCHAR(150)` | `NULL` | Info lokasi rak buku fisik |
| `file_path` | `TEXT` | `NULL` | Path relatif di `storage/uploads` |
| `original_filename` | `VARCHAR(255)` | `NULL` | Nama file asli tersanitasi |
| `file_mime` | `VARCHAR(100)` | `NULL` | MIME type tervalidasi (`application/pdf`, dll.) |
| `file_size` | `BIGINT` | `NULL` | Ukuran file dalam bytes |
| `view_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung tayangan/pratinjau |
| `download_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung unduhan |
| `created_by` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Admin/Dosen pengunggah |
| `search_vector` | `TSVECTOR` | `GENERATED ALWAYS AS (...) STORED` | Vektor Full-Text Search |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.7 `journals` (Jurnal Mahasiswa/Internal & Eksternal)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik jurnal |
| `journal_type` | `journal_type` | `NOT NULL` | `internal_student` atau `external` |
| `title` | `VARCHAR(350)` | `NOT NULL` | Judul artikel jurnal |
| `authors` | `TEXT` | `NOT NULL` | Daftar penulis |
| `publisher_journal` | `VARCHAR(255)` | `NULL` | Nama jurnal/penerbit (misal `IEEE Access`) |
| `prodi_id` | `UUID` | `NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT` | Program studi |
| `year` | `SMALLINT` | `NOT NULL` | Tahun publikasi |
| `volume_issue` | `VARCHAR(100)` | `NULL` | Info Volume/Nomor |
| `doi` | `VARCHAR(150)` | `NULL` | Digital Object Identifier (untuk `external`) |
| `external_url` | `TEXT` | `NULL` | Link URL sumber eksternal (wajib jika `external`) |
| `abstract` | `TEXT` | `NOT NULL DEFAULT ''` | Abstrak artikel |
| `keywords` | `TEXT` | `NOT NULL DEFAULT ''` | Kata kunci dipisah koma |
| `file_path` | `TEXT` | `NULL` | Path file PDF (wajib jika `internal_student`) |
| `original_filename` | `VARCHAR(255)` | `NULL` | Nama file asli tersanitasi |
| `file_mime` | `VARCHAR(100)` | `NULL` | `application/pdf` |
| `file_size` | `BIGINT` | `NULL` | Ukuran file dalam bytes |
| `view_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung tayangan |
| `download_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung unduhan PDF / klik eksternal |
| `created_by` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Dosen/Admin pengunggah |
| `search_vector` | `TSVECTOR` | `GENERATED ALWAYS AS (...) STORED` | Vektor Full-Text Search |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.8 `theses` (Arsip Skripsi Alumni)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik skripsi |
| `title` | `VARCHAR(350)` | `NOT NULL` | Judul skripsi |
| `author_name` | `VARCHAR(200)` | `NOT NULL` | Nama penulis (alumni) |
| `nim` | `VARCHAR(50)` | `NOT NULL` | NIM penulis |
| `prodi_id` | `UUID` | `NOT NULL REFERENCES prodi(id) ON DELETE RESTRICT` | Program studi |
| `graduation_year` | `SMALLINT` | `NOT NULL` | Tahun lulus |
| `supervisor_1` | `VARCHAR(200)` | `NOT NULL` | Dosen Pembimbing 1 |
| `supervisor_2` | `VARCHAR(200)` | `NULL` | Dosen Pembimbing 2 (opsional) |
| `abstract` | `TEXT` | `NOT NULL DEFAULT ''` | Abstrak skripsi |
| `keywords` | `TEXT` | `NOT NULL DEFAULT ''` | Kata kunci |
| `is_downloadable` | `BOOLEAN` | `NOT NULL DEFAULT FALSE` | `FALSE` = Read-Only untuk Mahasiswa |
| `file_path` | `TEXT` | `NOT NULL` | Path relatif file PDF di storage |
| `original_filename` | `VARCHAR(255)` | `NOT NULL` | Nama file asli tersanitasi |
| `file_mime` | `VARCHAR(100)` | `NOT NULL DEFAULT 'application/pdf'` | MIME type file |
| `file_size` | `BIGINT` | `NOT NULL` | Ukuran file dalam bytes |
| `view_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung tayangan/pratinjau |
| `download_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung unduhan |
| `created_by` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Admin pengunggah |
| `search_vector` | `TSVECTOR` | `GENERATED ALWAYS AS (...) STORED` | Vektor Full-Text Search |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.9 `downloads` (Pusat Unduhan)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik dokumen |
| `category` | `download_category` | `NOT NULL` | `template`, `guideline`, `form`, atau `calendar` |
| `title` | `VARCHAR(255)` | `NOT NULL` | Nama dokumen |
| `description` | `TEXT` | `NOT NULL DEFAULT ''` | Deskripsi singkat |
| `version_label` | `VARCHAR(50)` | `NULL` | Versi / Tahun ajaran (misal `2026/2027`) |
| `file_path` | `TEXT` | `NOT NULL` | Path relatif di storage |
| `original_filename` | `VARCHAR(255)` | `NOT NULL` | Nama file asli tersanitasi |
| `file_mime` | `VARCHAR(100)` | `NOT NULL` | MIME type file |
| `file_size` | `BIGINT` | `NOT NULL` | Ukuran file dalam bytes |
| `download_count` | `INTEGER` | `NOT NULL DEFAULT 0` | Penghitung unduhan |
| `created_by` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Admin pengunggah |
| `search_vector` | `TSVECTOR` | `GENERATED ALWAYS AS (...) STORED` | Vektor Full-Text Search |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu dibuat |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu diperbarui |

### 3.10 `bookmarks` (Koleksi Tersimpan Pengguna)
| Kolom | Tipe Data | Constraint | Deskripsi |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | ID unik bookmark |
| `user_id` | `UUID` | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` | Pemilik bookmark |
| `item_type` | `catalog_resource_type` | `NOT NULL` | `library`, `journal`, `thesis`, atau `download` |
| `item_id` | `UUID` | `NOT NULL` | ID entri pada tabel terkait |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT NOW()` | Waktu disimpan |

- **Unique Constraint:** `UNIQUE (user_id, item_type, item_id)` agar satu item tidak bisa di-bookmark dua kali oleh user yang sama.

---

## 4. Strategi Indeks & Full-Text Search (FTS)

Untuk memenuhi target `< 200 ms` pada `PRD.md`, setiap tabel katalog memiliki kolom `search_vector` terindeks `GIN`:

### 4.1 Contoh Definisi `search_vector` (Generated Column)
Pada tabel `theses`:
```sql
search_vector TSVECTOR GENERATED ALWAYS AS (
  setweight(to_tsvector('indonesian', coalesce(title, '')), 'A') ||
  setweight(to_tsvector('indonesian', coalesce(author_name, '') || ' ' || coalesce(nim, '')), 'B') ||
  setweight(to_tsvector('indonesian', coalesce(keywords, '') || ' ' || coalesce(supervisor_1, '') || ' ' || coalesce(supervisor_2, '')), 'C') ||
  setweight(to_tsvector('indonesian', coalesce(abstract, '')), 'D')
) STORED
```
*(Konfigurasi `'indonesian'` atau `'simple'` digunakan secara konsisten di `to_tsvector` dan `plainto_tsquery`; `'simple'` direkomendasikan bila koleksi mencakup banyak istilah Inggris/teknis agar tidak terkena stemming berlebihan).*

### 4.2 Daftar Indeks Utama
```sql
-- Full-Text Search (GIN)
CREATE INDEX idx_library_search_gin ON library_items USING GIN (search_vector);
CREATE INDEX idx_journals_search_gin ON journals USING GIN (search_vector);
CREATE INDEX idx_theses_search_gin ON theses USING GIN (search_vector);
CREATE INDEX idx_downloads_search_gin ON downloads USING GIN (search_vector);

-- Filter & Sorting Cepat (B-Tree)
CREATE INDEX idx_library_filter ON library_items (item_type, prodi_id, course_id, year DESC);
CREATE INDEX idx_journals_filter ON journals (journal_type, prodi_id, year DESC);
CREATE INDEX idx_theses_filter ON theses (prodi_id, graduation_year DESC);
CREATE INDEX idx_downloads_category ON downloads (category, created_at DESC);
CREATE INDEX idx_bookmarks_user ON bookmarks (user_id, item_type, created_at DESC);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id, expires_at);
```

---

## 5. Aturan Integritas & Migrasi

1. **Sinkronisasi `API.md`:** Nilai boolean `has_file` pada response JSON `API.md` diturunkan langsung dari ekspresi `(file_path IS NOT NULL)` di query `sqlc`.
2. **Atomic Counter:** Penambahan `view_count` dan `download_count` wajib dilakukan via query atomik (`SET view_count = view_count + 1`) tanpa *read-modify-write* di aplikasi.
3. **Skema Baru:** Perubahan tabel wajib dibuat melalui pasangan migrasi baru `migrations/0000XX_*.up.sql` dan `.down.sql`, lalu diikuti `make sqlc`.
