package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/handler"
	"repotif/internal/security"
	"repotif/internal/service"
	"repotif/internal/storage"
)

type stubCatalogRepo struct {
	theses    map[uuid.UUID]domain.Thesis
	library   map[uuid.UUID]domain.LibraryItem
	journals  map[uuid.UUID]domain.Journal
	downloads map[uuid.UUID]domain.DownloadItem
	bookmarks map[string]domain.Bookmark
	searchFn  func(domain.SearchFilter) ([]domain.SearchResult, int64)
}

func (r *stubCatalogRepo) ListLibraryItems(context.Context, domain.LibraryFilter) ([]domain.LibraryItem, int64, error) {
	return []domain.LibraryItem{}, 0, nil
}
func (r *stubCatalogRepo) GetLibraryItemByID(_ context.Context, id uuid.UUID) (domain.LibraryItem, error) {
	if item, ok := r.library[id]; ok {
		return item, nil
	}
	return domain.LibraryItem{}, domain.ErrNotFound
}
func (r *stubCatalogRepo) CreateLibraryItem(_ context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if r.library == nil {
		r.library = make(map[uuid.UUID]domain.LibraryItem)
	}
	item.HasFile = item.FilePath != ""
	r.library[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) UpdateLibraryItem(_ context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	existing, ok := r.library[item.ID]
	if !ok {
		return domain.LibraryItem{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	r.library[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) DeleteLibraryItem(_ context.Context, id uuid.UUID) error {
	if _, ok := r.library[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.library, id)
	return nil
}
func (r *stubCatalogRepo) IncrementLibraryViewCount(context.Context, uuid.UUID) error {
	return nil
}
func (r *stubCatalogRepo) IncrementLibraryDownloadCount(context.Context, uuid.UUID) error {
	return nil
}
func (r *stubCatalogRepo) ListJournals(context.Context, domain.JournalFilter) ([]domain.Journal, int64, error) {
	return []domain.Journal{}, 0, nil
}
func (r *stubCatalogRepo) GetJournalByID(_ context.Context, id uuid.UUID) (domain.Journal, error) {
	if j, ok := r.journals[id]; ok {
		return j, nil
	}
	return domain.Journal{}, domain.ErrNotFound
}
func (r *stubCatalogRepo) CreateJournal(_ context.Context, item domain.Journal) (domain.Journal, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if r.journals == nil {
		r.journals = make(map[uuid.UUID]domain.Journal)
	}
	item.HasFile = item.FilePath != ""
	r.journals[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) UpdateJournal(_ context.Context, item domain.Journal) (domain.Journal, error) {
	existing, ok := r.journals[item.ID]
	if !ok {
		return domain.Journal{}, domain.ErrNotFound
	}
	item.CreatedBy = existing.CreatedBy
	item.HasFile = item.FilePath != ""
	r.journals[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) DeleteJournal(_ context.Context, id uuid.UUID) error {
	if _, ok := r.journals[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.journals, id)
	return nil
}
func (r *stubCatalogRepo) IncrementJournalViewCount(context.Context, uuid.UUID) error { return nil }
func (r *stubCatalogRepo) IncrementJournalDownloadCount(context.Context, uuid.UUID) error {
	return nil
}
func (r *stubCatalogRepo) ListTheses(context.Context, domain.ThesisFilter) ([]domain.Thesis, int64, error) {
	return []domain.Thesis{}, 0, nil
}
func (r *stubCatalogRepo) GetThesisByID(_ context.Context, id uuid.UUID) (domain.Thesis, error) {
	t, ok := r.theses[id]
	if !ok {
		return domain.Thesis{}, domain.ErrNotFound
	}
	return t, nil
}
func (r *stubCatalogRepo) CreateThesis(_ context.Context, item domain.Thesis) (domain.Thesis, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if r.theses == nil {
		r.theses = make(map[uuid.UUID]domain.Thesis)
	}
	item.HasFile = item.FilePath != ""
	r.theses[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) UpdateThesis(_ context.Context, item domain.Thesis) (domain.Thesis, error) {
	if _, ok := r.theses[item.ID]; !ok {
		return domain.Thesis{}, domain.ErrNotFound
	}
	item.HasFile = item.FilePath != ""
	r.theses[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) DeleteThesis(_ context.Context, id uuid.UUID) error {
	if _, ok := r.theses[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.theses, id)
	return nil
}
func (r *stubCatalogRepo) IncrementThesisViewCount(context.Context, uuid.UUID) error { return nil }
func (r *stubCatalogRepo) IncrementThesisDownloadCount(context.Context, uuid.UUID) error {
	return nil
}
func (r *stubCatalogRepo) ListDownloads(_ context.Context, _ domain.DownloadFilter) ([]domain.DownloadItem, int64, error) {
	out := make([]domain.DownloadItem, 0, len(r.downloads))
	for _, d := range r.downloads {
		out = append(out, d)
	}
	return out, int64(len(out)), nil
}
func (r *stubCatalogRepo) GetDownloadByID(_ context.Context, id uuid.UUID) (domain.DownloadItem, error) {
	if d, ok := r.downloads[id]; ok {
		return d, nil
	}
	return domain.DownloadItem{}, domain.ErrNotFound
}
func (r *stubCatalogRepo) CreateDownload(_ context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if r.downloads == nil {
		r.downloads = make(map[uuid.UUID]domain.DownloadItem)
	}
	item.HasFile = item.FilePath != ""
	r.downloads[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) UpdateDownload(_ context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	if _, ok := r.downloads[item.ID]; !ok {
		return domain.DownloadItem{}, domain.ErrNotFound
	}
	item.HasFile = item.FilePath != ""
	r.downloads[item.ID] = item
	return item, nil
}
func (r *stubCatalogRepo) DeleteDownload(_ context.Context, id uuid.UUID) error {
	if _, ok := r.downloads[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.downloads, id)
	return nil
}
func (r *stubCatalogRepo) IncrementDownloadCount(context.Context, uuid.UUID) error { return nil }
func (r *stubCatalogRepo) ListBookmarksByUser(_ context.Context, userID uuid.UUID, _ *domain.CatalogResourceType) ([]domain.Bookmark, error) {
	var out []domain.Bookmark
	for _, b := range r.bookmarks {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	return out, nil
}
func (r *stubCatalogRepo) CreateBookmark(_ context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) (domain.Bookmark, error) {
	if r.bookmarks == nil {
		r.bookmarks = make(map[string]domain.Bookmark)
	}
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
func (r *stubCatalogRepo) DeleteBookmark(_ context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) error {
	key := userID.String() + ":" + string(itemType) + ":" + itemID.String()
	if _, exists := r.bookmarks[key]; !exists {
		return domain.ErrNotFound
	}
	delete(r.bookmarks, key)
	return nil
}
func (r *stubCatalogRepo) CheckCatalogResourceExists(context.Context, domain.CatalogResourceType, uuid.UUID) (bool, error) {
	return true, nil
}
func (r *stubCatalogRepo) GetHomeStats(context.Context) (domain.HomeStats, error) {
	return domain.HomeStats{TotalTheses: int64(len(r.theses))}, nil
}
func (r *stubCatalogRepo) ListRecentCollections(context.Context, int32) ([]domain.HomeCollectionItem, error) {
	return []domain.HomeCollectionItem{}, nil
}
func (r *stubCatalogRepo) GlobalSearch(_ context.Context, f domain.SearchFilter) ([]domain.SearchResult, int64, error) {
	if r.searchFn != nil {
		res, total := r.searchFn(f)
		return res, total, nil
	}
	return []domain.SearchResult{}, 0, nil
}
func (r *stubCatalogRepo) ListAnnouncements(context.Context, *bool) ([]domain.Announcement, error) {
	return []domain.Announcement{}, nil
}

func TestCatalogAndFileHandlers_RBACAndRangeStreaming(t *testing.T) {
	ctx := context.Background()
	jwtMgr, err := security.NewJWTManager("super-secret-key-for-testing-1234", 15*time.Minute)
	if err != nil {
		t.Fatalf("jwt manager: %v", err)
	}

	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("local storage: %v", err)
	}

	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n")
	stored, err := store.Put(ctx, "thesis", "pdf", bytes.NewReader(pdfBytes))
	if err != nil {
		t.Fatalf("put pdf: %v", err)
	}

	thesisID := uuid.New()
	repo := &stubCatalogRepo{
		theses: map[uuid.UUID]domain.Thesis{
			thesisID: {
				ID:               thesisID,
				Title:            "Skripsi Read Only",
				AuthorName:       "Siti",
				NIM:              "2021001",
				ProdiID:          uuid.New(),
				GraduationYear:   2025,
				Supervisor1:      "Dr. Hendra",
				IsDownloadable:   false,
				HasFile:          true,
				FilePath:         stored.RelativePath,
				OriginalFilename: "skripsi-siti.pdf",
				FileMime:         "application/pdf",
				FileSize:         stored.Size,
			},
		},
	}

	fileSvc := service.NewFileService(repo, store, 25, 15)
	catalogSvc := service.NewCatalogService(repo, repo, fileSvc)

	r := handler.NewRouter(handler.RouterDeps{
		AllowedOrigins:     []string{"http://localhost:5173"},
		JWTManager:         jwtMgr,
		CatalogService:     catalogSvc,
		FileService:        fileSvc,
		MaxThesisEbookMB:   25,
		MaxDefaultUploadMB: 15,
	})

	mhsToken, _, err := jwtMgr.IssueAccessToken(domain.User{
		ID:   uuid.New(),
		Role: domain.RoleMahasiswa,
		Name: "Budi",
	})
	if err != nil {
		t.Fatalf("generate mahasiswa token: %v", err)
	}
	dosenToken, _, err := jwtMgr.IssueAccessToken(domain.User{
		ID:   uuid.New(),
		Role: domain.RoleDosen,
		Name: "Dr. Hendra",
	})
	if err != nil {
		t.Fatalf("generate dosen token: %v", err)
	}

	// 1. Public /home & /search return 200
	for _, path := range []string{"/api/v1/home", "/api/v1/search?q=skripsi"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d (%s)", path, rec.Code, rec.Body.String())
		}
	}

	// 2. Guest cannot access /bookmarks or /files/*
	for _, path := range []string{
		"/api/v1/bookmarks",
		"/api/v1/files/thesis/" + thesisID.String() + "/preview",
		"/api/v1/files/thesis/" + thesisID.String() + "/download",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for guest on %s, got %d", path, rec.Code)
		}
	}

	// 3. Mahasiswa cannot mutate /library, /journals, /theses, /downloads
	for _, path := range []string{"/api/v1/library", "/api/v1/journals", "/api/v1/theses", "/api/v1/downloads"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Authorization", "Bearer "+mhsToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for mahasiswa POST %s, got %d", path, rec.Code)
		}
	}

	// 4. Dosen cannot POST /theses or /downloads
	for _, path := range []string{"/api/v1/theses", "/api/v1/downloads"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Authorization", "Bearer "+dosenToken)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for dosen POST %s, got %d", path, rec.Code)
		}
	}

	// 5. Mahasiswa gets 403 READ_ONLY_RESTRICTED on read-only thesis download
	dlReq := httptest.NewRequest(http.MethodGet, "/api/v1/files/thesis/"+thesisID.String()+"/download", nil)
	dlReq.Header.Set("Authorization", "Bearer "+mhsToken)
	dlRec := httptest.NewRecorder()
	r.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on read-only thesis download, got %d", dlRec.Code)
	}
	var errBody struct {
		Success bool `json:"success"`
		Error   struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(dlRec.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if errBody.Error.Code != "READ_ONLY_RESTRICTED" {
		t.Fatalf("expected READ_ONLY_RESTRICTED, got %s", errBody.Error.Code)
	}

	// 6. Mahasiswa CAN preview read-only thesis with Range header -> 206 Partial Content
	prevReq := httptest.NewRequest(http.MethodGet, "/api/v1/files/thesis/"+thesisID.String()+"/preview", nil)
	prevReq.Header.Set("Authorization", "Bearer "+mhsToken)
	prevReq.Header.Set("Range", "bytes=0-15")
	prevRec := httptest.NewRecorder()
	r.ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content on ranged preview, got %d (%s)", prevRec.Code, prevRec.Body.String())
	}
	if ct := prevRec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("expected application/pdf, got %s", ct)
	}

	// 7. Dosen CAN download read-only thesis -> 200 OK
	dosenDLReq := httptest.NewRequest(http.MethodGet, "/api/v1/files/thesis/"+thesisID.String()+"/download", nil)
	dosenDLReq.Header.Set("Authorization", "Bearer "+dosenToken)
	dosenDLRec := httptest.NewRecorder()
	r.ServeHTTP(dosenDLRec, dosenDLReq)
	if dosenDLRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for dosen download, got %d", dosenDLRec.Code)
	}

	// 8. Previewing non-PDF file (e.g. .docx in library) returns 400 Bad Request
	nonPDFID := uuid.New()
	repo.library = map[uuid.UUID]domain.LibraryItem{
		nonPDFID: {
			ID:               nonPDFID,
			ItemType:         domain.LibraryTypeTeachingMaterial,
			Title:            "Slide Kuliah",
			HasFile:          true,
			FilePath:         stored.RelativePath,
			OriginalFilename: strPtr("slide.docx"),
			FileMime:         strPtr("application/vnd.openxmlformats-officedocument.wordprocessingml.document"),
		},
	}
	nonPDFReq := httptest.NewRequest(http.MethodGet, "/api/v1/files/library/"+nonPDFID.String()+"/preview", nil)
	nonPDFReq.Header.Set("Authorization", "Bearer "+mhsToken)
	nonPDFRec := httptest.NewRecorder()
	r.ServeHTTP(nonPDFRec, nonPDFReq)
	if nonPDFRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for non-PDF preview, got %d (%s)", nonPDFRec.Code, nonPDFRec.Body.String())
	}
}

func strPtr(s string) *string { return &s }

func newMultipartRequest(t *testing.T, method, target string, fields map[string]string, fileField, filename string, fileContent []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	if fileField != "" && filename != "" {
		fw, err := mw.CreateFormFile(fileField, filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write(fileContent); err != nil {
			t.Fatalf("write file content: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(method, target, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestCatalogCRUD_Search_JournalValidation_Ownership(t *testing.T) {
	jwtMgr, err := security.NewJWTManager("super-secret-key-for-testing-1234", 15*time.Minute)
	if err != nil {
		t.Fatalf("jwt manager: %v", err)
	}
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("local storage: %v", err)
	}

	prodiID := uuid.New()
	repo := &stubCatalogRepo{
		searchFn: func(f domain.SearchFilter) ([]domain.SearchResult, int64) {
			if strings.Contains(strings.ToLower(f.Query), "algoritma") {
				return []domain.SearchResult{
					{
						ID:           uuid.New(),
						ResourceType: string(domain.ResourceLibrary),
						Title:        "Algoritma & Struktur Data",
						Author:       "Dr. Hendra",
						Year:         2026,
						ProdiName:    strPtr("Teknik Informatika"),
					},
				}, 1
			}
			return []domain.SearchResult{}, 0
		},
	}

	fileSvc := service.NewFileService(repo, store, 25, 15)
	catalogSvc := service.NewCatalogService(repo, repo, fileSvc)
	r := handler.NewRouter(handler.RouterDeps{
		AllowedOrigins:     []string{"http://localhost:5173"},
		JWTManager:         jwtMgr,
		CatalogService:     catalogSvc,
		FileService:        fileSvc,
		MaxThesisEbookMB:   25,
		MaxDefaultUploadMB: 15,
	})

	adminToken, _, _ := jwtMgr.IssueAccessToken(domain.User{ID: uuid.New(), Role: domain.RoleAdmin, Name: "Admin"})
	dosenAToken, _, _ := jwtMgr.IssueAccessToken(domain.User{ID: uuid.New(), Role: domain.RoleDosen, Name: "Dosen A"})
	dosenBToken, _, _ := jwtMgr.IssueAccessToken(domain.User{ID: uuid.New(), Role: domain.RoleDosen, Name: "Dosen B"})
	mhsToken, _, _ := jwtMgr.IssueAccessToken(domain.User{ID: uuid.New(), Role: domain.RoleMahasiswa, Name: "Mahasiswa"})

	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n")

	// 1. Library CRUD & Dosen Ownership
	bookReq := newMultipartRequest(t, http.MethodPost, "/api/v1/library", map[string]string{
		"item_type":   "book",
		"title":       "Buku Ajar Terlarang Untuk Dosen",
		"author_name": "Penulis",
		"prodi_id":    prodiID.String(),
		"year":        "2026",
	}, "", "", nil)
	bookReq.Header.Set("Authorization", "Bearer "+dosenAToken)
	bookRec := httptest.NewRecorder()
	r.ServeHTTP(bookRec, bookReq)
	if bookRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when dosen creates book, got %d", bookRec.Code)
	}

	courseID := uuid.New()
	matReq := newMultipartRequest(t, http.MethodPost, "/api/v1/library", map[string]string{
		"item_type":   "teaching_material",
		"title":       "Modul Algoritma",
		"author_name": "Dosen A",
		"prodi_id":    prodiID.String(),
		"course_id":   courseID.String(),
		"year":        "2026",
	}, "file", "modul.pdf", pdfBytes)
	matReq.Header.Set("Authorization", "Bearer "+dosenAToken)
	matRec := httptest.NewRecorder()
	r.ServeHTTP(matRec, matReq)
	if matRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for dosen teaching_material, got %d (%s)", matRec.Code, matRec.Body.String())
	}
	var matResp struct {
		Data domain.LibraryItem `json:"data"`
	}
	if err := json.Unmarshal(matRec.Body.Bytes(), &matResp); err != nil {
		t.Fatalf("decode matResp: %v", err)
	}

	// Dosen B cannot delete Dosen A's teaching_material
	delOtherReq := httptest.NewRequest(http.MethodDelete, "/api/v1/library/"+matResp.Data.ID.String(), nil)
	delOtherReq.Header.Set("Authorization", "Bearer "+dosenBToken)
	delOtherRec := httptest.NewRecorder()
	r.ServeHTTP(delOtherRec, delOtherReq)
	if delOtherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when dosenB deletes dosenA material, got %d", delOtherRec.Code)
	}

	// 2. Journal Validation (internal_student vs external)
	badInternalReq := newMultipartRequest(t, http.MethodPost, "/api/v1/journals", map[string]string{
		"journal_type": "internal_student",
		"title":        "Jurnal Tanpa PDF",
		"authors":      "Budi",
		"prodi_id":     prodiID.String(),
		"year":         "2026",
	}, "", "", nil)
	badInternalReq.Header.Set("Authorization", "Bearer "+dosenAToken)
	badInternalRec := httptest.NewRecorder()
	r.ServeHTTP(badInternalRec, badInternalReq)
	if badInternalRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for internal_student without PDF, got %d (%s)", badInternalRec.Code, badInternalRec.Body.String())
	}

	badExternalReq := newMultipartRequest(t, http.MethodPost, "/api/v1/journals", map[string]string{
		"journal_type": "external",
		"title":        "Jurnal Tanpa Link",
		"authors":      "Dosen A",
		"prodi_id":     prodiID.String(),
		"year":         "2026",
	}, "", "", nil)
	badExternalReq.Header.Set("Authorization", "Bearer "+dosenAToken)
	badExternalRec := httptest.NewRecorder()
	r.ServeHTTP(badExternalRec, badExternalReq)
	if badExternalRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for external without URL/DOI, got %d (%s)", badExternalRec.Code, badExternalRec.Body.String())
	}

	goodExternalReq := newMultipartRequest(t, http.MethodPost, "/api/v1/journals", map[string]string{
		"journal_type": "external",
		"title":        "Jurnal Terindeks",
		"authors":      "Dosen A",
		"prodi_id":     prodiID.String(),
		"year":         "2026",
		"external_url": "https://ieeexplore.ieee.org/document/999",
	}, "", "", nil)
	goodExternalReq.Header.Set("Authorization", "Bearer "+dosenAToken)
	goodExternalRec := httptest.NewRecorder()
	r.ServeHTTP(goodExternalRec, goodExternalReq)
	if goodExternalRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid external journal, got %d (%s)", goodExternalRec.Code, goodExternalRec.Body.String())
	}

	// 3. Theses CRUD (Admin)
	thesisReq := newMultipartRequest(t, http.MethodPost, "/api/v1/theses", map[string]string{
		"title":           "Rancang Bangun Sistem",
		"author_name":     "Ani",
		"nim":             "2021009",
		"prodi_id":        prodiID.String(),
		"graduation_year": "2026",
		"supervisor_1":    "Dr. Hendra",
		"is_downloadable": "false",
	}, "file", "skripsi.pdf", pdfBytes)
	thesisReq.Header.Set("Authorization", "Bearer "+adminToken)
	thesisRec := httptest.NewRecorder()
	r.ServeHTTP(thesisRec, thesisReq)
	if thesisRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin POST /theses, got %d (%s)", thesisRec.Code, thesisRec.Body.String())
	}

	// 4. Downloads CRUD (Admin)
	dlCreateReq := newMultipartRequest(t, http.MethodPost, "/api/v1/downloads", map[string]string{
		"category": "template",
		"title":    "Template Skripsi 2026",
	}, "file", "template.pdf", pdfBytes)
	dlCreateReq.Header.Set("Authorization", "Bearer "+adminToken)
	dlCreateRec := httptest.NewRecorder()
	r.ServeHTTP(dlCreateRec, dlCreateReq)
	if dlCreateRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin POST /downloads, got %d (%s)", dlCreateRec.Code, dlCreateRec.Body.String())
	}

	// 5. Bookmarks (Create -> 201, Duplicate -> 409, Delete -> 200)
	bmBody, _ := json.Marshal(map[string]string{
		"item_type": "library",
		"item_id":   matResp.Data.ID.String(),
	})
	bmReq := httptest.NewRequest(http.MethodPost, "/api/v1/bookmarks", bytes.NewReader(bmBody))
	bmReq.Header.Set("Authorization", "Bearer "+mhsToken)
	bmRec := httptest.NewRecorder()
	r.ServeHTTP(bmRec, bmReq)
	if bmRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for POST /bookmarks, got %d (%s)", bmRec.Code, bmRec.Body.String())
	}

	bmDupReq := httptest.NewRequest(http.MethodPost, "/api/v1/bookmarks", bytes.NewReader(bmBody))
	bmDupReq.Header.Set("Authorization", "Bearer "+mhsToken)
	bmDupRec := httptest.NewRecorder()
	r.ServeHTTP(bmDupRec, bmDupReq)
	if bmDupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate bookmark, got %d", bmDupRec.Code)
	}

	bmDelReq := httptest.NewRequest(http.MethodDelete, "/api/v1/bookmarks/library/"+matResp.Data.ID.String(), nil)
	bmDelReq.Header.Set("Authorization", "Bearer "+mhsToken)
	bmDelRec := httptest.NewRecorder()
	r.ServeHTTP(bmDelRec, bmDelReq)
	if bmDelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for DELETE /bookmarks, got %d", bmDelRec.Code)
	}

	// 6. Global Search returns paginated results
	searchReq := httptest.NewRequest(http.MethodGet, "/api/v1/search?q=algoritma", nil)
	searchRec := httptest.NewRecorder()
	r.ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET /search, got %d", searchRec.Code)
	}
	var searchResp struct {
		Success bool                  `json:"success"`
		Data    []domain.SearchResult `json:"data"`
		Meta    struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(searchRec.Body.Bytes(), &searchResp); err != nil {
		t.Fatalf("decode searchResp: %v", err)
	}
	if !searchResp.Success || len(searchResp.Data) != 1 || searchResp.Meta.Total != 1 {
		t.Fatalf("unexpected search response: %+v", searchResp)
	}
}
