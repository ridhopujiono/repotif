package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"repotif/internal/config"
	"repotif/internal/security"
	"repotif/internal/storage"
)

func main() {
	count := flag.Int("count", 0, "Jumlah data katalog dummy yang di-generate (misal: -count=1000)")
	clean := flag.Bool("clean", false, "Hapus seluruh data katalog (library_items, journals, theses, downloads, bookmarks) dan file seed")
	flag.Parse()

	if *clean {
		if err := runClean(); err != nil {
			slog.Error("seed_clean_failed", "error", err)
			os.Exit(1)
		}
		return
	}

	if err := run(*count); err != nil {
		slog.Error("seed_failed", "error", err)
		os.Exit(1)
	}
}

func run(targetCatalogCount int) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			slog.Warn("seed_tx_rollback", "error", rollbackErr)
		}
	}()

	prodiIDs := make(map[string]uuid.UUID)
	prodis := []struct {
		code string
		name string
	}{
		{"TI", "Teknik Informatika"},
		{"SI", "Sistem Informasi"},
		{"TE", "Teknik Elektro"},
	}

	for _, p := range prodis {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO prodi (code, name)
			VALUES ($1, $2)
			ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, p.code, p.name).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed prodi %s: %w", p.code, err)
		}
		prodiIDs[p.code] = id
	}

	courses := []struct {
		prodiCode string
		code      string
		name      string
		semester  int16
	}{
		{"TI", "IF101", "Algoritma dan Pemrograman", 1},
		{"TI", "IF204", "Pemrograman Web Lanjut", 4},
		{"TI", "IF301", "Basis Data Terdistribusi", 5},
		{"SI", "SI102", "Sistem Informasi Manajemen", 2},
	}

	for _, c := range courses {
		if _, err := tx.Exec(ctx, `
			INSERT INTO courses (prodi_id, code, name, semester)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (code) DO NOTHING
		`, prodiIDs[c.prodiCode], c.code, c.name, c.semester); err != nil {
			return fmt.Errorf("seed course %s: %w", c.code, err)
		}
	}

	seedUsers := []struct {
		name       string
		email      string
		identifier string
		password   string
		role       string
		prodiCode  string
	}{
		{
			name:       "Administrator Repotif",
			email:      "admin@repotif.ac.id",
			identifier: "ADMIN001",
			password:   "AdminRepotif2026!",
			role:       "admin",
		},
		{
			name:       "Dr. Hendra Wijaya, M.T.",
			email:      "hendra.wijaya@repotif.ac.id",
			identifier: "0011223344",
			password:   "DosenRepotif2026!",
			role:       "dosen",
			prodiCode:  "TI",
		},
		{
			name:       "Budi Santoso",
			email:      "budi.santoso@repotif.ac.id",
			identifier: "202210370311001",
			password:   "MahasiswaRepotif2026!",
			role:       "mahasiswa",
			prodiCode:  "TI",
		},
	}

	var adminID, dosenID uuid.UUID
	for _, u := range seedUsers {
		hash, err := security.HashPassword(u.password)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", u.identifier, err)
		}

		var prodiID *uuid.UUID
		if u.prodiCode != "" {
			id := prodiIDs[u.prodiCode]
			prodiID = &id
		}

		var id uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO users (name, email, identifier, password_hash, role, prodi_id, is_active)
			VALUES ($1, $2, $3, $4, $5::user_role, $6, TRUE)
			ON CONFLICT (identifier) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, u.name, u.email, u.identifier, hash, u.role, prodiID).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", u.identifier, err)
		}
		if u.role == "admin" {
			adminID = id
		} else if u.role == "dosen" {
			dosenID = id
		}
	}

	var announcementCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM announcements`).Scan(&announcementCount); err != nil {
		return fmt.Errorf("count announcements: %w", err)
	}
	if announcementCount == 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO announcements (title, content, is_published, created_by)
			VALUES ($1, $2, TRUE, $3)
		`,
			"Selamat Datang di Portal Repositori Akademik Repotif",
			"Portal repositori akademik dan perpustakaan digital kini tersedia untuk mengakses buku, bahan ajar, jurnal, skripsi, dan dokumen akademik.",
			adminID,
		); err != nil {
			return fmt.Errorf("seed announcement: %w", err)
		}
	}

	var seededCatalog int
	if targetCatalogCount > 0 {
		var err error
		seededCatalog, err = seedCatalogBulk(ctx, tx, cfg.StorageDir, prodiIDs, adminID, dosenID, targetCatalogCount)
		if err != nil {
			return fmt.Errorf("seed catalog bulk: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	slog.Info("seed_completed",
		"prodi_count", len(prodis),
		"courses_count", len(courses),
		"users_count", len(seedUsers),
		"catalog_seeded_now", seededCatalog,
		"admin_email", "admin@repotif.ac.id",
		"admin_identifier", "ADMIN001",
	)
	return nil
}

func runClean() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			slog.Warn("seed_clean_tx_rollback", "error", rollbackErr)
		}
	}()

	var deletedBookmarks, deletedLib, deletedJrn, deletedThs, deletedDl int64

	tag, err := tx.Exec(ctx, `DELETE FROM bookmarks`)
	if err != nil {
		return fmt.Errorf("delete bookmarks: %w", err)
	}
	deletedBookmarks = tag.RowsAffected()

	tag, err = tx.Exec(ctx, `DELETE FROM library_items`)
	if err != nil {
		return fmt.Errorf("delete library_items: %w", err)
	}
	deletedLib = tag.RowsAffected()

	tag, err = tx.Exec(ctx, `DELETE FROM journals`)
	if err != nil {
		return fmt.Errorf("delete journals: %w", err)
	}
	deletedJrn = tag.RowsAffected()

	tag, err = tx.Exec(ctx, `DELETE FROM theses`)
	if err != nil {
		return fmt.Errorf("delete theses: %w", err)
	}
	deletedThs = tag.RowsAffected()

	tag, err = tx.Exec(ctx, `DELETE FROM downloads`)
	if err != nil {
		return fmt.Errorf("delete downloads: %w", err)
	}
	deletedDl = tag.RowsAffected()

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit clean tx: %w", err)
	}

	seedStorageDir := cfg.StorageDir + "/seed"
	if err := os.RemoveAll(seedStorageDir); err != nil {
		slog.Warn("remove_seed_storage_dir", "dir", seedStorageDir, "error", err)
	}

	slog.Info("seed_clean_completed",
		"deleted_bookmarks", deletedBookmarks,
		"deleted_library_items", deletedLib,
		"deleted_journals", deletedJrn,
		"deleted_theses", deletedThs,
		"deleted_downloads", deletedDl,
	)
	return nil
}

type seededCourse struct {
	id       uuid.UUID
	prodiID  uuid.UUID
	semester int16
}

func seedCatalogBulk(
	ctx context.Context,
	tx pgx.Tx,
	storageDir string,
	prodiIDs map[string]uuid.UUID,
	adminID uuid.UUID,
	dosenID uuid.UUID,
	targetTotal int,
) (int, error) {
	var existingTotal int
	if err := tx.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM library_items) +
			(SELECT COUNT(*) FROM journals) +
			(SELECT COUNT(*) FROM theses) +
			(SELECT COUNT(*) FROM downloads)
	`).Scan(&existingTotal); err != nil {
		return 0, fmt.Errorf("count existing catalog: %w", err)
	}

	remaining := targetTotal - existingTotal
	if remaining <= 0 {
		slog.Info("seed_catalog_skipped", "existing_total", existingTotal, "target_total", targetTotal)
		return 0, nil
	}

	rows, err := tx.Query(ctx, `SELECT id, prodi_id, semester FROM courses ORDER BY code`)
	if err != nil {
		return 0, fmt.Errorf("query courses: %w", err)
	}
	var courses []seededCourse
	for rows.Next() {
		var c seededCourse
		if err := rows.Scan(&c.id, &c.prodiID, &c.semester); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan course: %w", err)
		}
		courses = append(courses, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate courses: %w", err)
	}

	store, err := storage.NewLocalStorage(storageDir)
	if err != nil {
		return 0, fmt.Errorf("init storage: %w", err)
	}
	samplePDF, err := store.Put(ctx, "seed", "pdf", bytes.NewReader(buildSamplePDF()))
	if err != nil {
		return 0, fmt.Errorf("store sample pdf: %w", err)
	}

	prodiList := make([]uuid.UUID, 0, len(prodiIDs))
	for _, id := range prodiIDs {
		prodiList = append(prodiList, id)
	}

	topics := []string{
		"Algoritma dan Struktur Data",
		"Sistem Terdistribusi",
		"Pembelajaran Mesin Terapan",
		"Keamanan Jaringan Kampus",
		"Arsitektur Microservices dengan Go",
		"Optimasi Basis Data Relasional",
		"Rekayasa Perangkat Lunak Modern",
		"Komputasi Awan dan Kontainerisasi",
		"Pengolahan Citra Digital",
		"Sistem Informasi Akademik Terpadu",
	}
	authors := []string{
		"Dr. Hendra Wijaya, M.T.",
		"Prof. Siti Rahmawati, Ph.D.",
		"Ahmad Fauzi, M.Kom.",
		"Dewi Kartika, M.T.",
		"Rizky Pratama",
		"Nadia Putri",
		"Fajar Nugroho",
		"Siti Aminah",
	}
	publishers := []string{
		"Penerbit Informatika",
		"Andi Publisher",
		"Repotif Press",
		"IEEE Access",
		"Springer Lecture Notes",
	}

	// Proporsi distribusi: 35% library, 30% journal, 25% thesis, 10% download.
	libCount := (remaining * 35) / 100
	jrnCount := (remaining * 30) / 100
	thsCount := (remaining * 25) / 100
	dlCount := remaining - libCount - jrnCount - thsCount

	now := time.Now().UTC()

	// 1. Library Items (Book, E-Book, Teaching Material)
	libRows := make([][]any, 0, libCount)
	for i := 0; i < libCount; i++ {
		topic := topics[i%len(topics)]
		author := authors[i%len(authors)]
		pub := publishers[i%len(publishers)]
		prodiID := prodiList[i%len(prodiList)]
		year := int16(2018 + (i % 9))
		createdAt := now.Add(-time.Duration(i) * time.Hour)

		if i%2 == 0 {
			// Book / E-Book
			isbn := fmt.Sprintf("978-602-%04d-%02d-%d", 1000+(i%9000), i%100, i%10)
			shelf := fmt.Sprintf("Gedung Perpustakaan Lt. %d - Rak TI-%02d", 1+(i%3), 1+(i%20))
			var filePath, origName, fileMime *string
			var fileSize *int64
			if i%4 == 0 {
				p := samplePDF.RelativePath
				n := fmt.Sprintf("ebook-%04d.pdf", i+1)
				m := "application/pdf"
				sz := samplePDF.Size
				filePath, origName, fileMime, fileSize = &p, &n, &m, &sz
			}
			libRows = append(libRows, []any{
				"book",
				fmt.Sprintf("%s Edisi %d (#%04d)", topic, 1+(i%4), i+1),
				author,
				pub,
				isbn,
				prodiID,
				nil,
				year,
				nil,
				fmt.Sprintf("Buku referensi akademik mengenai %s untuk mahasiswa dan peneliti.", topic),
				shelf,
				filePath,
				origName,
				fileMime,
				fileSize,
				i % 120,
				i % 45,
				adminID,
				createdAt,
				createdAt,
			})
		} else {
			// Teaching Material
			course := courses[i%len(courses)]
			p := samplePDF.RelativePath
			n := fmt.Sprintf("bahan-ajar-%04d.pdf", i+1)
			m := "application/pdf"
			sz := samplePDF.Size
			libRows = append(libRows, []any{
				"teaching_material",
				fmt.Sprintf("Modul Kuliah %s Pertemuan %d (#%04d)", topic, 1+(i%14), i+1),
				"Dr. Hendra Wijaya, M.T.",
				"Fakultas Teknik",
				nil,
				course.prodiID,
				course.id,
				year,
				course.semester,
				fmt.Sprintf("Materi perkuliahan terstruktur topik %s semester %d.", topic, course.semester),
				nil,
				&p,
				&n,
				&m,
				&sz,
				i % 95,
				i % 60,
				dosenID,
				createdAt,
				createdAt,
			})
		}
	}
	if _, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"library_items"},
		[]string{
			"item_type", "title", "author_name", "publisher", "isbn",
			"prodi_id", "course_id", "year", "semester", "description",
			"shelf_location", "file_path", "original_filename", "file_mime", "file_size",
			"view_count", "download_count", "created_by", "created_at", "updated_at",
		},
		pgx.CopyFromRows(libRows),
	); err != nil {
		return 0, fmt.Errorf("copy library_items: %w", err)
	}

	// 2. Journals (Internal Student vs External)
	jrnRows := make([][]any, 0, jrnCount)
	for i := 0; i < jrnCount; i++ {
		topic := topics[i%len(topics)]
		author := authors[i%len(authors)]
		prodiID := prodiList[i%len(prodiList)]
		year := int16(2019 + (i % 8))
		vol := fmt.Sprintf("Vol. %d No. %d", 1+(i%10), 1+(i%4))
		createdAt := now.Add(-time.Duration(i) * time.Hour)

		if i%2 == 0 {
			p := samplePDF.RelativePath
			n := fmt.Sprintf("jurnal-internal-%04d.pdf", i+1)
			m := "application/pdf"
			sz := samplePDF.Size
			jrnRows = append(jrnRows, []any{
				"internal_student",
				fmt.Sprintf("Analisis Implementasi %s pada Skala Kampus (#%04d)", topic, i+1),
				author,
				"Jurnal Mahasiswa Repotif",
				prodiID,
				year,
				vol,
				nil,
				nil,
				fmt.Sprintf("Artikel ilmiah mahasiswa yang membahas studi kasus %s secara empiris.", topic),
				fmt.Sprintf("%s, mahasiswa, riset kampus", topic),
				&p,
				&n,
				&m,
				&sz,
				i % 150,
				i % 50,
				dosenID,
				createdAt,
				createdAt,
			})
		} else {
			doi := fmt.Sprintf("10.1109/REPOTIF.%d.%05d", year, i+1)
			extURL := fmt.Sprintf("https://doi.org/%s", doi)
			jrnRows = append(jrnRows, []any{
				"external",
				fmt.Sprintf("Empirical Study of %s in Higher Education (#%04d)", topic, i+1),
				author,
				publishers[i%len(publishers)],
				prodiID,
				year,
				vol,
				&doi,
				&extURL,
				fmt.Sprintf("Publikasi jurnal eksternal terindeks mengenai %s.", topic),
				fmt.Sprintf("%s, international journal, indexed", topic),
				nil,
				nil,
				nil,
				nil,
				i % 180,
				i % 75,
				dosenID,
				createdAt,
				createdAt,
			})
		}
	}
	if _, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"journals"},
		[]string{
			"journal_type", "title", "authors", "publisher_journal", "prodi_id",
			"year", "volume_issue", "doi", "external_url", "abstract", "keywords",
			"file_path", "original_filename", "file_mime", "file_size",
			"view_count", "download_count", "created_by", "created_at", "updated_at",
		},
		pgx.CopyFromRows(jrnRows),
	); err != nil {
		return 0, fmt.Errorf("copy journals: %w", err)
	}

	// 3. Theses (Skripsi)
	thsRows := make([][]any, 0, thsCount)
	for i := 0; i < thsCount; i++ {
		topic := topics[i%len(topics)]
		prodiID := prodiList[i%len(prodiList)]
		gradYear := int16(2020 + (i % 7))
		nim := fmt.Sprintf("20%02d1037031%04d", 18+(i%6), i+1)
		isDownloadable := i%3 == 0 // 2/3 Read-Only, 1/3 Downloadable
		createdAt := now.Add(-time.Duration(i) * time.Hour)

		thsRows = append(thsRows, []any{
			fmt.Sprintf("Rancang Bangun %s Berbasis Web (#%04d)", topic, i+1),
			fmt.Sprintf("Mahasiswa Alumni %04d", i+1),
			nim,
			prodiID,
			gradYear,
			"Dr. Hendra Wijaya, M.T.",
			"Ahmad Fauzi, M.Kom.",
			fmt.Sprintf("Tugas akhir yang merancang dan menguji solusi %s dengan pendekatan terukur.", topic),
			fmt.Sprintf("%s, skripsi, tugas akhir", topic),
			isDownloadable,
			samplePDF.RelativePath,
			fmt.Sprintf("skripsi-%s.pdf", nim),
			"application/pdf",
			samplePDF.Size,
			i % 200,
			i % 30,
			adminID,
			createdAt,
			createdAt,
		})
	}
	if _, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"theses"},
		[]string{
			"title", "author_name", "nim", "prodi_id", "graduation_year",
			"supervisor_1", "supervisor_2", "abstract", "keywords", "is_downloadable",
			"file_path", "original_filename", "file_mime", "file_size",
			"view_count", "download_count", "created_by", "created_at", "updated_at",
		},
		pgx.CopyFromRows(thsRows),
	); err != nil {
		return 0, fmt.Errorf("copy theses: %w", err)
	}

	// 4. Downloads (Pusat Unduhan)
	dlCategories := []string{"template", "guideline", "form", "calendar"}
	dlRows := make([][]any, 0, dlCount)
	for i := 0; i < dlCount; i++ {
		cat := dlCategories[i%len(dlCategories)]
		createdAt := now.Add(-time.Duration(i) * time.Hour)
		dlRows = append(dlRows, []any{
			cat,
			fmt.Sprintf("Dokumen Resmi %s Akademik #%03d", cat, i+1),
			fmt.Sprintf("Dokumen standar kampus kategori %s untuk keperluan administrasi akademik.", cat),
			fmt.Sprintf("v1.%d", i%10),
			samplePDF.RelativePath,
			fmt.Sprintf("dokumen-%s-%03d.pdf", cat, i+1),
			"application/pdf",
			samplePDF.Size,
			i % 300,
			adminID,
			createdAt,
			createdAt,
		})
	}
	if _, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"downloads"},
		[]string{
			"category", "title", "description", "version_label",
			"file_path", "original_filename", "file_mime", "file_size",
			"download_count", "created_by", "created_at", "updated_at",
		},
		pgx.CopyFromRows(dlRows),
	); err != nil {
		return 0, fmt.Errorf("copy downloads: %w", err)
	}

	return remaining, nil
}

func buildSamplePDF() []byte {
	return []byte("%PDF-1.4\n" +
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n" +
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>\nendobj\n" +
		"4 0 obj\n<< /Length 68 >>\nstream\nBT\n/F1 16 Tf\n72 720 Td\n(Repotif Sample Academic Document) Tj\nET\nendstream\nendobj\n" +
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n" +
		"xref\n0 6\n0000000000 65535 f \n0000000009 00000 n \n0000000058 00000 n \n0000000115 00000 n \n0000000241 00000 n \n0000000359 00000 n \n" +
		"trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n429\n%%EOF\n")
}
