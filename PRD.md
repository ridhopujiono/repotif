# Product Requirements Document (PRD)
## Portal Repositori Akademik & Perpustakaan Digital

**Versi:** 1.0  
**Tanggal:** 17 Desember 2026  
**Bahasa Implementasi:** Go (Golang)  
**Status:** Draft Spesifikasi Awal

---

## 1. Product Overview & Goals

### 1.1 Ringkasan Produk
**Portal Repositori Akademik & Perpustakaan Digital** adalah aplikasi web berbasis katalog yang berfungsi sebagai pusat referensi akademik dan dokumen kampus. Aplikasi ini memungkinkan civitas akademika (Admin, Dosen, dan Mahasiswa) untuk mencari, memfilter, membaca pratinjau (melalui PDF viewer terintegrasi), serta mengunduh berbagai koleksi digital seperti e-book, informasi lokasi rak buku fisik, bahan ajar mata kuliah, jurnal ilmiah, arsip skripsi alumni, dan dokumen administratif kampus.

Sistem ini dirancang ringan, cepat, dan berfokus penuh pada **efisiensi penemuan informasi (search & discovery)** serta **kemudahan akses katalog** tanpa beban kompleksitas transaksi sirkulasi perpustakaan fisik.

### 1.2 Tujuan Utama (Product Goals)
1. **Kecepatan Pencarian & Penemuan Koleksi:** Menyediakan pencarian global dan filter multi-atribut yang responsif sehingga pengguna dapat menemukan referensi dalam hitungan detik.
2. **Sentralisasi Referensi Akademik & Dokumen Kampus:** Menyatukan bahan ajar dosen, jurnal internal/eksternal, arsip skripsi, katalog buku, dan formulir/pedoman kampus dalam satu portal terpadu.
3. **Kemudahan Akses & Pratinjau:** Mendukung pratinjau PDF langsung di browser serta pengunduhan yang aman dan terkontrol sesuai hak akses peran.
4. **Tata Kelola Katalog yang Sederhana:** Memudahkan Admin dan Dosen dalam mengunggah, memperbarui, dan mengorganisasi koleksi berdasarkan Program Studi (Prodi), Mata Kuliah, Tahun, dan Kategori.

### 1.3 Target Metrik Keberhasilan (KPI)
- **Waktu Respons Pencarian:** `< 200 ms` (p95) untuk kueri pencarian katalog standar.
- **Time-to-Preview:** Dokumen PDF mulai ter-render di pratinjau dalam `< 2 detik` untuk ukuran berkas standar (`<= 10 MB`).
- **Ketersediaan Layanan:** Uptime minimal `99.5%` pada jam operasional akademik.

---

## 2. User Roles & Permission Matrix

### 2.1 Definisi Peran (Roles)
1. **Publik / Guest (Belum Login):** Pengunjung umum yang mengakses portal tanpa autentikasi. Diperbolehkan melihat halaman Beranda, mencari katalog, serta melihat **metadata publik** (judul, penulis, tahun, prodi, abstrak, dan lokasi rak buku fisik), namun **tidak dapat** mengunduh berkas, melihat pratinjau PDF penuh, atau menyimpan bookmark (diarahkan untuk login terlebih dahulu). *Catatan: Dokumen di Pusat Unduhan yang bersifat publik (seperti kalender akademik atau template umum) dapat dikonfigurasi opsional agar dapat diunduh Guest atau tetap mewajibkan login sesuai kebijakan kampus; default v1 mewajibkan login untuk konsistensi pelacakan dan keamanan, kecuali metadata katalog.*
2. **Mahasiswa:** Pengguna terautentikasi dengan akses **Read-Only** terhadap seluruh katalog yang diizinkan, dapat melakukan pencarian, filter, pratinjau PDF, mengunduh dokumen (kecuali skripsi yang disetel *read-only*), serta mengelola daftar Bookmark pribadi.
3. **Dosen:** Pengguna terautentikasi dengan seluruh hak akses Mahasiswa ditambah kemampuan untuk mengunggah & mengedit **Bahan Ajar** miliknya serta men-submit **Jurnal** (Internal maupun Eksternal).
4. **Admin:** Pengelola penuh sistem yang memiliki kontrol CRUD atas seluruh koleksi katalog (Buku/E-Book, Bahan Ajar, Jurnal, Skripsi, Pusat Unduhan), data master (Prodi, Kategori, Mata Kuliah), pengumuman Beranda, serta manajemen akun pengguna.

### 2.2 Matriks Hak Akses (Permission Matrix)

| Fitur / Aksi | Publik (Guest) | Mahasiswa | Dosen | Admin |
| :--- | :---: | :---: | :---: | :---: |
| **Akses Beranda, Pencarian & Filter Katalog** | ✅ (Metadata) | ✅ | ✅ | ✅ |
| **Lihat Detail & Metadata Koleksi** | ✅ | ✅ | ✅ | ✅ |
| **Lihat Lokasi Rak Buku Fisik** | ✅ | ✅ | ✅ | ✅ |
| **Pratinjau PDF (PDF Viewer)** | ❌ (Harus Login) | ✅ | ✅ | ✅ |
| **Unduh File PDF / Dokumen** | ❌ (Harus Login) | ✅* | ✅ | ✅ |
| **Buka Link Eksternal / DOI Jurnal** | ✅ (Tampilkan Link) | ✅ | ✅ | ✅ |
| **Simpan & Kelola Bookmark** | ❌ | ✅ | ✅ | ✅ |
| **Upload & Edit Bahan Ajar** | ❌ | ❌ | ✅ (Milik Sendiri) | ✅ (Semua) |
| **Submit & Edit Jurnal (Internal/Eksternal)** | ❌ | ❌ | ✅ (Milik Sendiri) | ✅ (Semua) |
| **Hapus Bahan Ajar / Jurnal** | ❌ | ❌ | ✅ (Milik Sendiri) | ✅ (Semua) |
| **CRUD Koleksi Buku / E-Book** | ❌ | ❌ | ❌ | ✅ |
| **CRUD Arsip Skripsi & Atur Opsi Read-Only** | ❌ | ❌ | ❌ | ✅ |
| **CRUD Pusat Unduhan** | ❌ | ❌ | ❌ | ✅ |
| **CRUD Pengumuman Beranda** | ❌ | ❌ | ❌ | ✅ |
| **Kelola Master Data (Prodi, Kategori, Mata Kuliah)** | ❌ | ❌ | ❌ | ✅ |
| **Kelola Akun Pengguna (Create, Reset, Nonaktifkan)** | ❌ | ❌ | ❌ | ✅ |

*\*Catatan Mahasiswa: Untuk koleksi **Skripsi** yang ditandai sebagai `Read-Only`, Mahasiswa hanya dapat membaca pratinjau PDF di viewer tanpa tombol/akses unduh file.*

---

## 3. Functional Requirements per Menu

Struktur navigasi utama (Navbar) terdiri atas 5 menu inti ditambah fitur pendukung akun/bookmark:

### 3.1 Menu 1: Beranda (`/`)
Beranda berfungsi sebagai pintu masuk utama untuk pencarian cepat dan ringkasan aktivitas katalog.
- **FR-HOME-01 — Global Search Bar:** Kotak pencarian terpusat yang mencari secara lintas kategori (Buku/E-Book, Bahan Ajar, Jurnal, Skripsi, dan Pusat Unduhan) berdasarkan judul, penulis/dosen, kata kunci/tag, ISBN/DOI, atau NIM/kode mata kuliah.
- **FR-HOME-02 — Statistik Ringkas Katalog:** Menampilkan kartu metrik jumlah koleksi aktif per jenis (misal: Total E-Book & Buku, Bahan Ajar, Jurnal, Skripsi, dan Dokumen Unduhan).
- **FR-HOME-03 — Koleksi Terbaru:** Menampilkan daftar koleksi yang baru ditambahkan (misal: 8–12 item terbaru) lengkap dengan badge jenis koleksi, judul, penulis/prodi, dan tautan langsung ke halaman detail.
- **FR-HOME-04 — Pengumuman Singkat:** Menampilkan 1–3 pengumuman kampus/perpustakaan terbaru yang dikelola oleh Admin (judul, tanggal, dan isi singkat).

### 3.2 Menu 2: Perpustakaan & Bahan Ajar (`/perpustakaan`)
Menu ini menggabungkan koleksi pustaka umum dan materi perkuliahan dengan pemisahan visual dan filter yang jelas.
- **FR-LIB-01 — Pemisahan Visual & Tab/Filter Tipe:** Pengguna dapat langsung beralih atau memfilter antara dua sub-tipe utama:
  1. **Buku & E-Book:** Koleksi referensi umum/teks.
  2. **Bahan Ajar:** Modul, diktat, dan slide perkuliahan per mata kuliah.
- **FR-LIB-02 — Fitur Khusus Buku & E-Book:**
  - Mendukung format digital (**E-Book PDF** yang dapat dipratinjau/diunduh) dan/atau referensi fisik (**Info Lokasi Rak Buku Fisik**, misal: `Gedung Perpustakaan Lt. 2 - Rak TI-04`).
  - Metadata meliputi: Judul, Penulis, Penerbit, Tahun Terbit, ISBN, Prodi/Kategori, Deskripsi, Lokasi Rak (opsional), dan Cover (opsional).
- **FR-LIB-03 — Fitur Khusus Bahan Ajar:**
  - Dikelompokkan dan dapat difilter berdasarkan **Program Studi (Prodi)**, **Mata Kuliah** (Kode & Nama MK), **Semester**, dan **Dosen Pengampu**.
  - Mendukung tipe berkas materi (PDF untuk pratinjau langsung, atau dokumen slide/modul seperti PPTX/DOCX/PDF untuk diunduh).
  - **Dosen** dapat mengunggah Bahan Ajar baru dan mengedit/menghapus Bahan Ajar yang diunggahnya sendiri.
- **FR-LIB-04 — Pencarian & Filter Lanjutan:** Filter berdasarkan Prodi, Kategori/Topik, Tahun Terbit, dan ketersediaan E-Book/Fisik.

### 3.3 Menu 3: Jurnal (`/jurnal`)
Menyediakan katalog publikasi ilmiah yang terbagi tegas menjadi dua jenis.
- **FR-JRN-01 — Tab/Filter Jenis Jurnal:** Pengguna dapat memfilter antara:
  1. **Jurnal Mahasiswa / Internal:** Artikel atau prosiding internal kampus yang berkas PDF-nya dihosting langsung di server.
  2. **Jurnal Eksternal:** Referensi jurnal terindeks eksternal (Sinta, Scopus, IEEE, Google Scholar, dll.) yang ditautkan melalui URL/DOI.
- **FR-JRN-02 — Perbedaan Input & Validasi Form:**
  - Saat memilih **Jurnal Internal**, form mewajibkan **upload file PDF** (beserta metadata: Judul, Penulis, NIM/NIDN opsional, Prodi, Tahun, Volume/Nomor, Abstrak, Kata Kunci).
  - Saat memilih **Jurnal Eksternal**, form mewajibkan **input URL atau DOI** yang valid (beserta metadata: Judul, Penulis, Nama Jurnal/Penerbit, Tahun, Prodi, Abstrak, Kata Kunci) dan **tidak** mengunggah file PDF lokal.
- **FR-JRN-03 — Aksi Pengguna pada Detail Jurnal:**
  - *Jurnal Internal:* Tombol Pratinjau PDF dan Unduh PDF.
  - *Jurnal Eksternal:* Tombol "Buka Tautan Jurnal / DOI" (membuka tab baru ke sumber eksternal dengan `rel="noopener noreferrer"`).
- **FR-JRN-04 — Hak Input Dosen & Admin:** Dosen dapat men-submit dan mengelola Jurnal miliknya; Admin dapat mengelola seluruh Jurnal.

### 3.4 Menu 4: Skripsi (`/skripsi`)
Arsip digital tugas akhir/skripsi alumni yang dikelola secara terpusat oleh Admin.
- **FR-THS-01 — Pengelolaan Eksklusif oleh Admin:** Hanya Admin yang dapat menambah, mengubah, atau menghapus data Skripsi (Mahasiswa dan Dosen tidak memiliki akses unggah/edit di menu ini).
- **FR-THS-02 — Metadata Skripsi Lengkap:** Mencakup Judul, Nama Penulis (Alumni), NIM, Program Studi, Tahun Lulus, Nama Pembimbing 1 & Pembimbing 2, Abstrak, Kata Kunci, serta file PDF Skripsi.
- **FR-THS-03 — Filter Spesifik Skripsi:** Filter berdasarkan **Tahun Lulus**, **Program Studi**, dan pencarian berdasarkan judul, penulis, NIM, atau pembimbing.
- **FR-THS-04 — Kontrol Akses Download vs Read-Only PDF:**
  - Setiap entri Skripsi memiliki flag konfigurasi `is_downloadable` (atau mode `download_allowed` vs `read_only`).
  - Jika disetel **Read-Only**, Mahasiswa hanya dapat membaca melalui PDF viewer terintegrasi (opsi unduh disembunyikan di UI dan endpoint download menolak permintaan dari role Mahasiswa dengan status `403 Forbidden`).
  - Admin dan Dosen tetap dapat mengunduh sesuai kebijakan akses penuh katalog (atau mengikuti aturan khusus jika Admin mengunci secara global; default: pembatasan read-only berlaku untuk Mahasiswa).

### 3.5 Menu 5: Pusat Unduhan (`/unduhan`)
Repositori terpusat untuk dokumen standar dan administratif akademik yang dikelola Admin.
- **FR-DWN-01 — Kategorisasi Dokumen:** Dokumen dikelompokkan ke dalam 4 kategori utama:
  1. **Template** (Template Skripsi, Template Jurnal, Cover Laporan)
  2. **Pedoman** (Buku Pedoman Akademik, Panduan Penulisan Tugas Akhir)
  3. **Formulir** (Formulir Akademik, Surat Permohonan, dll.)
  4. **Kalender** (Kalender Akademik per Tahun Ajaran)
- **FR-DWN-02 — Tampilan & Aksi:** Menampilkan daftar dokumen per kategori dengan informasi nama dokumen, deskripsi singkat, format file (PDF/DOCX/XLSX), ukuran file, versi/tanggal pembaruan, jumlah unduhan, serta tombol **Unduh** (dan **Pratinjau** jika berformat PDF).

### 3.6 Fitur Pendukung (Cross-Cutting Features)
- **FR-SUP-01 — Autentikasi & Profil Pengguna:**
  - Login menggunakan email/NIM/NIDN dan password.
  - Manajemen sesi aman (session/token), logout, dan ganti password mandiri.
- **FR-SUP-02 — Bookmark / Koleksi Tersimpan:**
  - Pengguna yang login (Mahasiswa, Dosen, Admin) dapat menandai/menyimpan item dari menu Perpustakaan & Bahan Ajar, Jurnal, Skripsi, maupun Pusat Unduhan ke halaman **Bookmark Saya** (`/bookmark`).
  - Pengguna dapat menghapus item dari daftar bookmark kapan saja.
- **FR-SUP-03 — Penghitung Views & Downloads:**
  - Setiap halaman detail koleksi mencatat jumlah tayangan (`view_count`).
  - Setiap aksi unduh file PDF/dokumen (atau klik tautan eksternal pada Jurnal Eksternal) mencatat jumlah unduhan/akses (`download_count`).
  - Data metrik ini ditampilkan pada halaman detail/kartu koleksi dan dapat dipantau ringkasannya di dashboard Admin.
- **FR-SUP-04 — PDF Viewer Terintegrasi:**
  - Halaman pratinjau menampilkan dokumen PDF secara langsung di browser (mendukung navigasi halaman, zoom in/out).
  - Untuk dokumen bertanda `Read-Only` (seperti Skripsi), viewer menonaktifkan tombol download bawaan UI.

---

## 4. Non-Functional Requirements (NFR)

### 4.1 Performa & Skalabilitas
- **NFR-PERF-01 — Kecepatan Pencarian:** Pencarian teks (judul, penulis, abstrak, kata kunci) harus memanfaatkan indeks database (seperti PostgreSQL Full-Text Search / `GIN` index atau SQLite `FTS5`) agar waktu eksekusi kueri tetap `< 200 ms` hingga puluhan ribu entri katalog.
- **NFR-PERF-02 — Efisiensi Penyajian File:** Pengiriman file PDF/dokumen oleh server Go harus mendukung *HTTP Range Requests* (`Accept-Ranges: bytes`) agar PDF viewer dapat memuat halaman secara bertahap (*streaming/chunked*) tanpa menunggu seluruh file terunduh.
- **NFR-PERF-03 — Concurrency:** Aplikasi Go harus mampu menangani minimal `200 concurrent users` secara stabil pada spesifikasi server standar kampus (2 vCPU, 2–4 GB RAM).

### 4.2 Keamanan (Security)
- **NFR-SEC-01 — Keamanan Akses File PDF (Protected File Serving):**
  - File PDF/dokumen yang diunggah **tidak boleh** diletakkan di folder statis publik yang bisa diakses langsung tanpa melewati pengecekan otorisasi (bypass URL langsung harus dicegah).
  - Seluruh permintaan pratinjau (`/preview`) dan unduh (`/download`) wajib melewati middleware autentikasi dan pengecekan hak akses (termasuk validasi flag `read_only` pada Skripsi untuk Mahasiswa).
- **NFR-SEC-02 — Validasi Upload Berkas:**
  - Validasi ekstensi dan *MIME type* aktual (*magic bytes* pada header file) di sisi server, bukan hanya mengandalkan ekstensi nama file.
  - Format yang diizinkan untuk pratinjau: `application/pdf`. Format tambahan untuk Bahan Ajar & Pusat Unduhan: `.pdf`, `.docx`, `.pptx`, `.xlsx` (sesuai konfigurasi tipe menu).
  - Sanitasi nama file yang disimpan di storage menggunakan UUID/hash untuk mencegah *Path Traversal* atau penimpaan file.
- **NFR-SEC-03 — Keamanan Autentikasi & Input:**
  - Password wajib di-hash menggunakan algoritma kuat (`bcrypt` atau `argon2id`).
  - Perlindungan terhadap SQL Injection (parameterized queries), XSS (output escaping pada HTML template), dan CSRF pada form mutasi state.

### 4.3 Batas Ukuran & Penyimpanan
- **NFR-STR-01 — Ukuran Maksimal Upload:**
  - **Skripsi & E-Book PDF:** Maksimal `25 MB` per file.
  - **Jurnal Internal PDF & Bahan Ajar:** Maksimal `15 MB` per file.
  - **Dokumen Pusat Unduhan:** Maksimal `15 MB` per file.
  - Batas ini harus ditegakkan baik di sisi klien (validasi awal UI) maupun di sisi server (`http.MaxBytesReader` pada Go) dengan pesan error yang informatif (`413 Payload Too Large`).

### 4.4 Usability & Responsivitas
- **NFR-UI-01 — Desain Responsif:** Antarmuka harus dapat digunakan dengan nyaman di desktop, tablet, maupun ponsel (khususnya untuk pencarian katalog dan membaca pratinjau).
- **NFR-UI-02 — Aksesibilitas & Kejelasan Status:** Pesan error, status kosong (*empty state*), indikator loading, dan label hak akses (misal badge "Read-Only" atau "Link Eksternal") harus ditampilkan secara jelas dalam Bahasa Indonesia yang konsisten.

---

## 5. Out of Scope (Di Luar Cakupan Versi 1.0)

Untuk menjaga fokus proyek sebagai portal katalog digital yang cepat dan sederhana, hal-hal berikut **secara eksplisit tidak termasuk** dalam versi ini:
1. **Sistem Sirkulasi & Peminjaman Buku Fisik:** Tidak ada fitur booking peminjaman buku, pencatatan tanggal pinjam/kembali, perpanjangan masa pinjam, maupun integrasi barcode/RFID peminjaman fisik.
2. **Sistem Denda & Pembayaran:** Tidak ada perhitungan keterlambatan, denda finansial, atau integrasi payment gateway.
3. **Workflow Approval Multi-Tahap yang Kompleks:** Tidak ada alur persetujuan berjenjang (misal: submit -> review kaprodi -> revisi -> ACC pustakawan). Bahan Ajar dan Jurnal yang disubmit oleh Dosen langsung berstatus aktif/terpublikasi (dengan kemampuan edit/hapus oleh Dosen pemilik atau Admin).
4. **Manajemen Hak Cipta DRM Tingkat Lanjut:** Tidak menggunakan enkripsi DRM pihak ketiga yang memerlukan aplikasi pembaca khusus; perlindungan read-only dilakukan melalui kontrol endpoint server dan konfigurasi viewer web.
5. **Integrasi OAI-PMH / Harvest Eksternal & SSO Kampus (v1):** Autentikasi menggunakan sistem akun internal terlebih dahulu; integrasi SSO (OAuth2/SAML/LDAP) dan protokol OAI-PMH dapat dipertimbangkan pada fase pengembangan berikutnya.
