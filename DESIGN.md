# Design System & Editorial Direction (`DESIGN.md`)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Design Read:** Reading this as: Academic Repository & Digital Library Catalog for university students, lecturers, and librarians, in a modern editorial library and scholarly journal style, dial ENERGY 1 / RHYTHM 2 / MOTION 1.  
**Dial:** `ENERGY 1 / RHYTHM 2 / MOTION 1`

---

## 1. Aesthetic Direction & Anti-Slop Rules

### 1.1 Arah Estetika Utama
Portal ini dirancang seperti **katalog perpustakaan modern dan jurnal ilmiah bereputasi**: tenang, berwibawa, padat informasi namun lega dibaca (*high information density, low visual clutter*). Fokus visual diarahkan sepenuhnya ke **pencarian referensi, pemindaian metadata akademik, dan kenyamanan membaca pratinjau PDF**.

- **ENERGY 1 (Calm):** Antarmuka tidak berteriak dengan animasi atau warna mencolok; kejelasan hierarki tipografi dan kontras menjadi daya tarik utama.
- **RHYTHM 2 (Balanced):** Komposisi bervariasi sesuai fungsi halaman (Beranda berfokus pada pencarian + daftar terbaru, halaman Katalog memakai daftar terstruktur dengan filter toolbar, halaman Detail memakai tata letak asimetris 2 kolom untuk pratinjau PDF dan panel metadata).
- **MOTION 1 (Hover & Focus Only):** Transisi terbatas pada hover state (`150ms ease`), focus ring keyboard, dan pembukaan/penutupan modal atau drawer mobile (menghormati `prefers-reduced-motion: reduce`).

### 1.2 Daftar Elemen Klise yang Dilarang (Anti-Slop Guardrails)
1. **Dilarang gradien generik:** Tidak ada gradien biru-ungu, cyan-ungu, atau *radial glow* di latar belakang.
2. **Dilarang shadow berlebihan & glassmorphism:** Permukaan kartu/baris katalog menggunakan garis batas tipis (`1px solid`) dan perbedaan nada kertas, bukan `box-shadow` tebal yang membuat seluruh halaman terasa melayang. Shadow ringan hanya digunakan pada elemen overlay (Modal / Dropdown).
3. **Dilarang hero section penuh jargon:** Halaman Beranda langsung menyajikan kotak pencarian global yang fungsional, ringkasan data asli dari API, koleksi terbaru, dan pengumuman singkat. Tidak ada slogan pemasaran seperti "Revolusi Perpustakaan Masa Depan".
4. **Dilarang ikon dekoratif & emoji:** Tidak ada emoji, tidak ada ikon *sparkle/magic/robot*, dan tidak ada kotak ikon berwarna di setiap baris katalog. Ikon hanya digunakan jika memperjelas aksi atau tipe berkas (misal: ikon unduh, bookmark, kunci *Read-Only*, atau tautan eksternal).
5. **Dilarang badge kapsul dekoratif:** Badge hanya dipakai untuk status fungsional nyata (`Read-Only`, `Link Eksternal`, `E-Book`, `Fisik`). Tidak ada badge "Baru", "Populer", atau titik status berkedip tanpa makna.
6. **Dilarang em dash (`—`) pada seluruh copy UI:** Gunakan koma (`,`), titik dua (`:`), titik (`.`), atau tanda kurung `()` sebagai pemisah kalimat.
7. **Dilarang statistik palsu & placebo controls:** Seluruh angka di Beranda atau detail dokumen wajib berasal dari respons API nyata. Setiap tombol, tab, filter, dan input pencarian harus benar-benar bekerja.

---

## 2. Color System

Palet warna dibatasi pada **netral kertas hangat** sebagai fondasi dan **1 warna aksen akademik** agar fokus pengguna tidak terpecah (R-29).

| Token | Nama | Hex | Penggunaan & Alasan (R-31) |
| :--- | :--- | :--- | :--- |
| `--bg-paper` | Warm Off-White | `#FAF9F6` | Latar belakang utama halaman; mengurangi silau layar putih murni saat membaca katalog atau abstrak dalam waktu lama. |
| `--bg-surface` | Crisp Paper | `#FFFFFF` | Latar tabel katalog, panel filter, kotak pencarian, dan panel metadata agar kontras dengan latar halaman tanpa perlu shadow. |
| `--bg-subtle` | Warm Stone | `#F3F1EC` | Latar header tabel, hover baris katalog, dan badge netral. |
| `--border-hairline` | Slate Hairline | `#E2DFD7` | Garis pemisah antar baris dan kontainer (`1px solid`), menjaga kepadatan informasi tetap rapi. |
| `--ink-primary` | Deep Ink | `#181A1F` | Teks utama, judul koleksi, dan isi abstrak (rasio kontras `> 15:1` di atas `#FAF9F6`, memenuhi WCAG AAA). |
| `--ink-secondary` | Muted Slate | `#4B5563` | Nama penulis, nama prodi, label form, dan keterangan sekunder (rasio kontras `> 7:1`, memenuhi WCAG AA/AAA). |
| `--accent-primary` | Ronggolawe Cobalt Blue | `#1E4E8C` | Satu aksen utama yang selaras dengan logo Prodi TI Unirow untuk tombol aksi primer (*Cari*, *Unduh PDF*, *Simpan*), link aktif navbar, dan focus indicator (rasio kontras `8.32:1` dengan teks putih). |
| `--accent-hover` | Deep Cobalt | `#163B6B` | State hover untuk tombol aksi primer. |
| `--status-readonly-bg` | Warm Amber Tint | `#FEF3C7` | Latar badge status `Read-Only` pada Skripsi terkunci. |
| `--status-readonly-ink` | Dark Amber | `#92400E` | Teks badge status `Read-Only` (kontras `> 7:1`). |
| `--status-error-bg` | Soft Crimson Tint | `#FEE2E2` | Latar kotak pesan error / validasi gagal. |
| `--status-error-ink` | Deep Crimson | `#991B1B` | Teks pesan error / aksi hapus. |

---

## 3. Typography

Pemilihan huruf memisahkan peran **judul karya ilmiah**, **antarmuka navigasi**, dan **kode pengenal akademik** agar mudah dipindai (R-06, R-31).

| Peran | Font Family | Fallback | Karakter & Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **Editorial Headings & Judul Koleksi** | **`Source Serif 4`** | `Georgia, serif` | Memberi karakter editorial jurnal ilmiah dan perpustakaan akademik; nyaman dibaca untuk judul skripsi atau artikel panjang. |
| **UI, Navigasi & Abstrak** | **`IBM Plex Sans`** | `system-ui, sans-serif` | Sangat netral, proporsi x-height jelas untuk tabel padat informasi, dan memiliki dukungan angka serta tanda baca yang rapi. |
| **Metadata Terstruktur** | **`IBM Plex Mono`** | `ui-monospace, monospace` | Dipakai khusus (dengan `font-variant-numeric: tabular-nums`) untuk NIM, ISBN, DOI, Tahun Terbit/Lulus, Nomor Rak, dan Ukuran File agar kolom angka sejajar lurus. |

### Skala Tipografi
- **Page Title (`h1`):** `Source Serif 4`, `28px`–`32px`, `font-weight: 600`, `line-height: 1.25`.
- **Detail Document Title (`h1`):** `Source Serif 4`, `24px`–`28px`, `font-weight: 600`, `line-height: 1.3`.
- **Catalog Item Title:** `Source Serif 4`, `17px`–`18px`, `font-weight: 600`, `line-height: 1.35`.
- **Body / Abstrak:** `IBM Plex Sans`, `15px`–`16px`, `line-height: 1.65`, lebar baca maksimal `68ch`.
- **UI Label / Table Header:** `IBM Plex Sans`, `13px`, `font-weight: 500`, warna `--ink-secondary`.
- **Identifier (NIM, DOI, Tahun, Rak):** `IBM Plex Mono`, `13px`, `tabular-nums`.

---

## 4. Layout & Component Specs

### 4.1 Navbar Bersih (Maksimal 5 Menu Utama)
- Tinggi navbar `64px`, latar `--bg-surface`, garis bawah `1px solid --border-hairline`.
- **Kiri:** Logo resmi Prodi Teknik Informatika Unirow (`36px–40px`) diikuti nama portal dalam tipografi `Source Serif 4` (`Repotif`).
- **Tengah (5 Menu Utama):**
  1. `Beranda` (`/`)
  2. `Perpustakaan & Bahan Ajar` (`/perpustakaan`)
  3. `Jurnal` (`/jurnal`)
  4. `Skripsi` (`/skripsi`)
  5. `Pusat Unduhan` (`/unduhan`)
  - Menu aktif ditandai dengan teks `--accent-primary`, `font-weight: 600`, dan garis bawah tipis `2px`.
- **Kanan:** Tautan `Bookmark` (jika login), nama/role user + menu dropdown profil/kelola (atau tombol `Masuk` jika Guest).
- **Mobile (`< 768px`):** Menu terlipat ke drawer dengan tombol trigger yang memiliki `aria-expanded` dan seluruh item memiliki tinggi sentuh minimal `44px` (R-03).

### 4.2 Global Search & Filter Toolbar
- **Beranda (`/`):** Satu fokus utama di atas lipatan layar: kotak pencarian lebar (`max-width: 720px`) dengan placeholder spesifik (`Cari judul buku, jurnal, NIM, atau nama dosen...`), dropdown opsional cakupan koleksi, dan tombol `Cari` berwarna `--accent-primary`.
- **Halaman Katalog (`/perpustakaan`, `/jurnal`, `/skripsi`, `/unduhan`):**
  - Menggunakan **Filter Toolbar horizontal** di atas daftar (atau sidebar sempit `240px` di layar desktop `>= 1024px`) berisi filter nyata sesuai menu: Prodi, Tahun, Tipe/Kategori, dan Mata Kuliah.
  - Filter aktif ditampilkan ringkas dengan tombol `Reset Filter`.

### 4.3 Tampilan Daftar Katalog (Structured List / Table)
- **Bukan Grid Kartu Seragam (R-14):** Koleksi **Jurnal**, **Skripsi**, dan **Pusat Unduhan** ditampilkan sebagai **daftar terstruktur / tabel editorial** berbaris rapat dengan garis pemisah `--border-hairline` (`1px solid`).
- Setiap baris menampilkan informasi yang dibutuhkan untuk mengambil keputusan cepat:
  - **Baris Utama:** Judul (`Source Serif 4`), diikuti badge fungsional bila relevan (`Read-Only`, `Link Eksternal`, atau `Tersedia di Rak`).
  - **Baris Metadata:** Penulis / Dosen, Program Studi, serta blok `IBM Plex Mono` untuk Tahun, NIM/DOI, atau Lokasi Rak Fisik.
  - **Aksi Kanan:** Tautan `Lihat Detail`, `Pratinjau`, atau `Unduh` (sesuai izin role).
- **Perpustakaan & Bahan Ajar:** Tab pemisah yang jelas di bagian atas antara **Buku & E-Book** dan **Bahan Ajar**.

### 4.4 Halaman Detail Dokumen & Embedded PDF Viewer
- **Tata Letak 2 Kolom (Desktop):**
  - **Kolom Kiri (Utama, ~68% lebar):**
    - Judul dokumen (`h1`), daftar penulis/pembimbing, abstrak/deskripsi (`max-width: 68ch`), dan kata kunci.
    - **Embedded PDF Viewer (`pdfjs-dist`):** Kontainer berbingkai `1px solid --border-hairline` dengan toolbar minimal: nomor halaman (`Hal 1 / 42`), tombol Previous/Next, Zoom (`-` / `+` / `100%`), dan tombol Fullscreen.
    - **Aturan Skripsi Read-Only:** Jika `is_downloadable == false` dan user adalah `mahasiswa`, toolbar viewer tidak merender tombol unduh, dan panel aksi hanya menampilkan keterangan `Dokumen ini bersifat Read-Only (hanya pratinjau)`.
  - **Kolom Kanan (Panel Metadata, ~32% lebar):**
    - Daftar key-value terstruktur: Program Studi, Tahun, NIM / ISBN / DOI, Pembimbing 1 & 2 (untuk Skripsi), Lokasi Rak Fisik (untuk Buku), Ukuran & Format File, serta metrik nyata `Dilihat` (`view_count`) dan `Diunduh` (`download_count`).
    - Tombol aksi primer (`Unduh PDF` / `Buka Tautan Jurnal`) dan tombol sekunder `Simpan Bookmark`.

### 4.5 Kelengkapan State & Aksesibilitas (R-27, R-32, R-39)
- **Empty State:** Menjelaskan alasan kosong dan aksi berikutnya (contoh: `"Belum ada skripsi yang cocok dengan filter Tahun 2024 dan Prodi Teknik Informatika. Atur ulang filter untuk melihat semua arsip."`).
- **Loading State:** Indikator loading yang jelas dengan label teks (`"Memuat daftar koleksi..."` atau `"Menyiapkan pratinjau PDF..."`).
- **Error State:** Pesan kegagalan yang jujur beserta tombol `Coba Lagi`.
- **Keyboard & Pointer:** Seluruh elemen interaktif memakai tag semantik asli (`<button>`, `<a href>`), memiliki `cursor: pointer`, dan focus ring `2px solid --accent-primary` dengan `outline-offset: 2px`.
