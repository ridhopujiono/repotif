package service_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/service"
	"repotif/internal/storage"
)

// --- Fake Storage & Repositories ---

type fakeCatalogRepo struct {
	libraries     map[uuid.UUID]domain.LibraryItem
	journals      map[uuid.UUID]domain.Journal
	theses        map[uuid.UUID]domain.Thesis
	downloads     map[uuid.UUID]domain.DownloadItem
	bookmarks     map[string]domain.Bookmark
	announcements []domain.Announcement
}

func newFakeCatalogRepo() *fakeCatalogRepo {
	return &fakeCatalogRepo{
		libraries: make(map[uuid.UUID]domain.LibraryItem),
		journals:  make(map[uuid.UUID]domain.Journal),
		theses:    make(map[uuid.UUID]domain.Thesis),
		downloads: make(map[uuid.UUID]domain.DownloadItem),
		bookmarks: make(map[string]domain.Bookmark),
	}
}

func (r *fakeCatalogRepo) ListLibraryItems(_ context.Context, _ domain.LibraryFilter) ([]domain.LibraryItem, int64, error) {
	out := make([]domain.LibraryItem, 0, len(r.libraries))
	for _, v := range r.libraries {
		out = append(out, v)
	}
	return out, int64(len(out)), nil
}

func (r *fakeCatalogRepo) GetLibraryItemByID(_ context.Context, id uuid.UUID) (domain.LibraryItem, error) {
	v, ok := r.libraries[id]
	if !ok {
		return domain.LibraryItem{}, domain.ErrNotFound
	}
	return v, nil
}

func (r *fakeCatalogRepo) CreateLibraryItem(_ context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	item.HasFile = item.FilePath != ""
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	r.libraries[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) UpdateLibraryItem(_ context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	existing, ok := r.libraries[item.ID]
	if !ok {
		return domain.LibraryItem{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	item.UpdatedAt = time.Now()
	r.libraries[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) DeleteLibraryItem(_ context.Context, id uuid.UUID) error {
	if _, ok := r.libraries[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.libraries, id)
	return nil
}

func (r *fakeCatalogRepo) IncrementLibraryViewCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.libraries[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.ViewCount++
	r.libraries[id] = v
	return nil
}

func (r *fakeCatalogRepo) IncrementLibraryDownloadCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.libraries[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.DownloadCount++
	r.libraries[id] = v
	return nil
}

func (r *fakeCatalogRepo) ListJournals(_ context.Context, _ domain.JournalFilter) ([]domain.Journal, int64, error) {
	out := make([]domain.Journal, 0, len(r.journals))
	for _, v := range r.journals {
		out = append(out, v)
	}
	return out, int64(len(out)), nil
}

func (r *fakeCatalogRepo) GetJournalByID(_ context.Context, id uuid.UUID) (domain.Journal, error) {
	v, ok := r.journals[id]
	if !ok {
		return domain.Journal{}, domain.ErrNotFound
	}
	return v, nil
}

func (r *fakeCatalogRepo) CreateJournal(_ context.Context, item domain.Journal) (domain.Journal, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	item.HasFile = item.FilePath != ""
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	r.journals[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) UpdateJournal(_ context.Context, item domain.Journal) (domain.Journal, error) {
	existing, ok := r.journals[item.ID]
	if !ok {
		return domain.Journal{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	item.UpdatedAt = time.Now()
	r.journals[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) DeleteJournal(_ context.Context, id uuid.UUID) error {
	if _, ok := r.journals[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.journals, id)
	return nil
}

func (r *fakeCatalogRepo) IncrementJournalViewCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.journals[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.ViewCount++
	r.journals[id] = v
	return nil
}

func (r *fakeCatalogRepo) IncrementJournalDownloadCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.journals[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.DownloadCount++
	r.journals[id] = v
	return nil
}

func (r *fakeCatalogRepo) ListTheses(_ context.Context, _ domain.ThesisFilter) ([]domain.Thesis, int64, error) {
	out := make([]domain.Thesis, 0, len(r.theses))
	for _, v := range r.theses {
		out = append(out, v)
	}
	return out, int64(len(out)), nil
}

func (r *fakeCatalogRepo) GetThesisByID(_ context.Context, id uuid.UUID) (domain.Thesis, error) {
	v, ok := r.theses[id]
	if !ok {
		return domain.Thesis{}, domain.ErrNotFound
	}
	return v, nil
}

func (r *fakeCatalogRepo) CreateThesis(_ context.Context, item domain.Thesis) (domain.Thesis, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	item.HasFile = item.FilePath != ""
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	r.theses[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) UpdateThesis(_ context.Context, item domain.Thesis) (domain.Thesis, error) {
	existing, ok := r.theses[item.ID]
	if !ok {
		return domain.Thesis{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	item.UpdatedAt = time.Now()
	r.theses[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) DeleteThesis(_ context.Context, id uuid.UUID) error {
	if _, ok := r.theses[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.theses, id)
	return nil
}

func (r *fakeCatalogRepo) IncrementThesisViewCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.theses[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.ViewCount++
	r.theses[id] = v
	return nil
}

func (r *fakeCatalogRepo) IncrementThesisDownloadCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.theses[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.DownloadCount++
	r.theses[id] = v
	return nil
}

func (r *fakeCatalogRepo) ListDownloads(_ context.Context, _ domain.DownloadFilter) ([]domain.DownloadItem, int64, error) {
	out := make([]domain.DownloadItem, 0, len(r.downloads))
	for _, v := range r.downloads {
		out = append(out, v)
	}
	return out, int64(len(out)), nil
}

func (r *fakeCatalogRepo) GetDownloadByID(_ context.Context, id uuid.UUID) (domain.DownloadItem, error) {
	v, ok := r.downloads[id]
	if !ok {
		return domain.DownloadItem{}, domain.ErrNotFound
	}
	return v, nil
}

func (r *fakeCatalogRepo) CreateDownload(_ context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	item.HasFile = item.FilePath != ""
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt
	r.downloads[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) UpdateDownload(_ context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	existing, ok := r.downloads[item.ID]
	if !ok {
		return domain.DownloadItem{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	item.UpdatedAt = time.Now()
	r.downloads[item.ID] = item
	return item, nil
}

func (r *fakeCatalogRepo) DeleteDownload(_ context.Context, id uuid.UUID) error {
	if _, ok := r.downloads[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.downloads, id)
	return nil
}

func (r *fakeCatalogRepo) IncrementDownloadCount(_ context.Context, id uuid.UUID) error {
	v, ok := r.downloads[id]
	if !ok {
		return domain.ErrNotFound
	}
	v.DownloadCount++
	r.downloads[id] = v
	return nil
}

func (r *fakeCatalogRepo) ListBookmarksByUser(_ context.Context, userID uuid.UUID, _ *domain.CatalogResourceType) ([]domain.Bookmark, error) {
	var out []domain.Bookmark
	for _, b := range r.bookmarks {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (r *fakeCatalogRepo) CreateBookmark(_ context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) (domain.Bookmark, error) {
	key := userID.String() + ":" + string(itemType) + ":" + itemID.String()
	if _, exists := r.bookmarks[key]; exists {
		return domain.Bookmark{}, domain.ErrConflict
	}
	b := domain.Bookmark{
		ID:        uuid.New(),
		UserID:    userID,
		ItemType:  itemType,
		ItemID:    itemID,
		CreatedAt: time.Now(),
	}
	r.bookmarks[key] = b
	return b, nil
}

func (r *fakeCatalogRepo) DeleteBookmark(_ context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) error {
	key := userID.String() + ":" + string(itemType) + ":" + itemID.String()
	if _, exists := r.bookmarks[key]; !exists {
		return domain.ErrNotFound
	}
	delete(r.bookmarks, key)
	return nil
}

func (r *fakeCatalogRepo) CheckCatalogResourceExists(_ context.Context, itemType domain.CatalogResourceType, itemID uuid.UUID) (bool, error) {
	switch itemType {
	case domain.ResourceLibrary:
		_, ok := r.libraries[itemID]
		return ok, nil
	case domain.ResourceJournal:
		_, ok := r.journals[itemID]
		return ok, nil
	case domain.ResourceThesis:
		_, ok := r.theses[itemID]
		return ok, nil
	case domain.ResourceDownload:
		_, ok := r.downloads[itemID]
		return ok, nil
	default:
		return false, domain.ErrValidation
	}
}

func (r *fakeCatalogRepo) GetHomeStats(_ context.Context) (domain.HomeStats, error) {
	return domain.HomeStats{
		TotalJournals:  int64(len(r.journals)),
		TotalTheses:    int64(len(r.theses)),
		TotalDownloads: int64(len(r.downloads)),
	}, nil
}

func (r *fakeCatalogRepo) ListRecentCollections(_ context.Context, _ int32) ([]domain.HomeCollectionItem, error) {
	return []domain.HomeCollectionItem{}, nil
}

func (r *fakeCatalogRepo) GlobalSearch(_ context.Context, _ domain.SearchFilter) ([]domain.SearchResult, int64, error) {
	return []domain.SearchResult{}, 0, nil
}

func (r *fakeCatalogRepo) ListAnnouncements(_ context.Context, _ *bool) ([]domain.Announcement, error) {
	return r.announcements, nil
}

func buildTestDOCX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := io.WriteString(w, "<xml/>"); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestFileService_UploadValidationAndReadOnlyProtection(t *testing.T) {
	ctx := context.Background()
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("init storage: %v", err)
	}
	repo := newFakeCatalogRepo()
	fileSvc := service.NewFileService(repo, store, 25, 15)

	// 1. Valid PDF upload with unsafe filename
	storedPDF, err := fileSvc.ValidateAndStoreUpload(ctx, "thesis", service.UploadInput{
		Filename: "../../etc/passwd\x00skripsi.pdf",
		Reader:   bytes.NewReader([]byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")),
	}, false, true)
	if err != nil {
		t.Fatalf("expected valid PDF upload, got %v", err)
	}
	if storedPDF.FileMime != "application/pdf" {
		t.Fatalf("expected application/pdf, got %s", storedPDF.FileMime)
	}
	if strings.Contains(storedPDF.OriginalFilename, "..") || strings.Contains(storedPDF.OriginalFilename, "/") {
		t.Fatalf("expected sanitized filename, got %q", storedPDF.OriginalFilename)
	}

	// 2. Fake PDF (HTML payload) must fail with ErrValidation
	_, err = fileSvc.ValidateAndStoreUpload(ctx, "thesis", service.UploadInput{
		Filename: "evil.pdf",
		Reader:   strings.NewReader("<html><script>alert(1)</script></html>"),
	}, false, true)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for fake PDF, got %v", err)
	}

	// 3. Valid DOCX when allowOffice=true, rejected when allowOffice=false
	docxBytes := buildTestDOCX(t)
	storedDOCX, err := fileSvc.ValidateAndStoreUpload(ctx, "library", service.UploadInput{
		Filename: "modul-01.docx",
		Reader:   bytes.NewReader(docxBytes),
	}, true, false)
	if err != nil {
		t.Fatalf("expected valid DOCX upload, got %v", err)
	}
	if !strings.Contains(storedDOCX.FileMime, "wordprocessingml") {
		t.Fatalf("unexpected DOCX mime: %s", storedDOCX.FileMime)
	}
	if _, err := fileSvc.ValidateAndStoreUpload(ctx, "thesis", service.UploadInput{
		Filename: "modul-01.docx",
		Reader:   bytes.NewReader(docxBytes),
	}, false, true); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for DOCX on PDF-only upload, got %v", err)
	}

	// 4. Oversized upload (> 15 MB) must fail with ErrPayloadTooLarge
	oversized := bytes.Repeat([]byte("A"), 15*1024*1024+10)
	copy(oversized[:5], []byte("%PDF-"))
	_, err = fileSvc.ValidateAndStoreUpload(ctx, "journal", service.UploadInput{
		Filename: "big.pdf",
		Reader:   bytes.NewReader(oversized),
	}, false, false)
	if !errors.Is(err, domain.ErrPayloadTooLarge) {
		t.Fatalf("expected ErrPayloadTooLarge, got %v", err)
	}

	// 5. Read-Only Thesis protection & preview range counter
	thesis, err := repo.CreateThesis(ctx, domain.Thesis{
		Title:            "Skripsi Terkunci",
		AuthorName:       "Dewi",
		NIM:              "2020101",
		ProdiID:          uuid.New(),
		GraduationYear:   2025,
		Supervisor1:      "Dr. Hendra",
		IsDownloadable:   false,
		FilePath:         storedPDF.RelativePath,
		OriginalFilename: storedPDF.OriginalFilename,
		FileMime:         storedPDF.FileMime,
		FileSize:         storedPDF.FileSize,
	})
	if err != nil {
		t.Fatalf("seed thesis: %v", err)
	}

	// Preview initial range increments view_count; subsequent range does not.
	_, r1, _, err := fileSvc.OpenForPreview(ctx, domain.ResourceThesis, thesis.ID, true)
	if err != nil {
		t.Fatalf("preview initial range: %v", err)
	}
	_ = r1.Close()

	_, r2, _, err := fileSvc.OpenForPreview(ctx, domain.ResourceThesis, thesis.ID, false)
	if err != nil {
		t.Fatalf("preview follow-up range: %v", err)
	}
	_ = r2.Close()

	gotThesis, _ := repo.GetThesisByID(ctx, thesis.ID)
	if gotThesis.ViewCount != 1 {
		t.Fatalf("expected view_count=1, got %d", gotThesis.ViewCount)
	}

	// Mahasiswa cannot download read-only thesis
	_, _, _, err = fileSvc.OpenForDownload(ctx, domain.ResourceThesis, thesis.ID, domain.RoleMahasiswa)
	if !errors.Is(err, domain.ErrReadOnlyRestricted) {
		t.Fatalf("expected ErrReadOnlyRestricted for mahasiswa, got %v", err)
	}

	// Dosen can download read-only thesis
	_, r3, _, err := fileSvc.OpenForDownload(ctx, domain.ResourceThesis, thesis.ID, domain.RoleDosen)
	if err != nil {
		t.Fatalf("expected dosen to download thesis, got %v", err)
	}
	_ = r3.Close()

	gotThesis, _ = repo.GetThesisByID(ctx, thesis.ID)
	if gotThesis.DownloadCount != 1 {
		t.Fatalf("expected download_count=1, got %d", gotThesis.DownloadCount)
	}
}

func TestCatalogService_BusinessRules(t *testing.T) {
	ctx := context.Background()
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("init storage: %v", err)
	}
	repo := newFakeCatalogRepo()
	fileSvc := service.NewFileService(repo, store, 25, 15)
	svc := service.NewCatalogService(repo, repo, fileSvc)

	dosenA := uuid.New()
	dosenB := uuid.New()
	prodiID := uuid.New()
	courseID := uuid.New()

	// Dosen cannot create book
	shelf := "Lt. 2 - Rak A1"
	_, err = svc.CreateLibraryItem(ctx, dosenA, domain.RoleDosen, service.UpsertLibraryInput{
		ItemType:      domain.LibraryTypeBook,
		Title:         "Buku Fisik",
		AuthorName:    "Penulis",
		ProdiID:       prodiID,
		Year:          2025,
		ShelfLocation: &shelf,
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when dosen creates book, got %v", err)
	}

	// Admin can create physical book without file
	book, err := svc.CreateLibraryItem(ctx, uuid.New(), domain.RoleAdmin, service.UpsertLibraryInput{
		ItemType:      domain.LibraryTypeBook,
		Title:         "Buku Fisik",
		AuthorName:    "Penulis",
		ProdiID:       prodiID,
		Year:          2025,
		ShelfLocation: &shelf,
	})
	if err != nil {
		t.Fatalf("expected admin to create physical book, got %v", err)
	}
	if book.HasFile {
		t.Fatalf("expected has_file=false for physical book")
	}

	// Dosen can create teaching_material and only owner can delete
	mat, err := svc.CreateLibraryItem(ctx, dosenA, domain.RoleDosen, service.UpsertLibraryInput{
		ItemType:   domain.LibraryTypeTeachingMaterial,
		Title:      "Modul Go",
		AuthorName: "Dosen A",
		ProdiID:    prodiID,
		CourseID:   &courseID,
		Year:       2026,
	})
	if err != nil {
		t.Fatalf("create teaching_material: %v", err)
	}
	if err := svc.DeleteLibraryItem(ctx, mat.ID, dosenB, domain.RoleDosen); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when dosenB deletes dosenA material, got %v", err)
	}

	// Journal validation: internal_student requires PDF; external requires URL/DOI
	_, err = svc.CreateJournal(ctx, dosenA, service.UpsertJournalInput{
		JournalType: domain.JournalTypeInternalStudent,
		Title:       "Jurnal Tanpa PDF",
		Authors:     "Mahasiswa",
		ProdiID:     prodiID,
		Year:        2026,
	})
	var valErr *domain.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for internal_student without PDF, got %v", err)
	}

	_, err = svc.CreateJournal(ctx, dosenA, service.UpsertJournalInput{
		JournalType: domain.JournalTypeExternal,
		Title:       "Jurnal Tanpa Link",
		Authors:     "Dosen",
		ProdiID:     prodiID,
		Year:        2026,
	})
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for external without URL/DOI, got %v", err)
	}

	extURL := "https://ieeexplore.ieee.org/document/123"
	extJournal, err := svc.CreateJournal(ctx, dosenA, service.UpsertJournalInput{
		JournalType: domain.JournalTypeExternal,
		Title:       "Jurnal IEEE",
		Authors:     "Dosen A",
		ProdiID:     prodiID,
		Year:        2026,
		ExternalURL: &extURL,
	})
	if err != nil {
		t.Fatalf("create external journal: %v", err)
	}

	clickedURL, err := svc.RecordExternalClick(ctx, extJournal.ID)
	if err != nil || clickedURL != extURL {
		t.Fatalf("expected external click URL %q, got %q (err=%v)", extURL, clickedURL, err)
	}

	// Bookmarks: duplicate returns ErrConflict, missing target returns ErrNotFound
	if _, err := svc.CreateBookmark(ctx, dosenA, domain.ResourceJournal, uuid.New()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing bookmark target, got %v", err)
	}
	if _, err := svc.CreateBookmark(ctx, dosenA, domain.ResourceJournal, extJournal.ID); err != nil {
		t.Fatalf("create bookmark: %v", err)
	}
	if _, err := svc.CreateBookmark(ctx, dosenA, domain.ResourceJournal, extJournal.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate bookmark, got %v", err)
	}

	_ = os.RemoveAll(t.TempDir())
}
