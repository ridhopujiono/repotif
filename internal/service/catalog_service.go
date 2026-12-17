package service

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"repotif/internal/domain"
)

// CatalogRepository defines persistence methods needed by CatalogService.
type CatalogRepository interface {
	ListLibraryItems(ctx context.Context, filter domain.LibraryFilter) ([]domain.LibraryItem, int64, error)
	GetLibraryItemByID(ctx context.Context, id uuid.UUID) (domain.LibraryItem, error)
	CreateLibraryItem(ctx context.Context, item domain.LibraryItem) (domain.LibraryItem, error)
	UpdateLibraryItem(ctx context.Context, item domain.LibraryItem) (domain.LibraryItem, error)
	DeleteLibraryItem(ctx context.Context, id uuid.UUID) error
	IncrementLibraryViewCount(ctx context.Context, id uuid.UUID) error

	ListJournals(ctx context.Context, filter domain.JournalFilter) ([]domain.Journal, int64, error)
	GetJournalByID(ctx context.Context, id uuid.UUID) (domain.Journal, error)
	CreateJournal(ctx context.Context, item domain.Journal) (domain.Journal, error)
	UpdateJournal(ctx context.Context, item domain.Journal) (domain.Journal, error)
	DeleteJournal(ctx context.Context, id uuid.UUID) error
	IncrementJournalViewCount(ctx context.Context, id uuid.UUID) error
	IncrementJournalDownloadCount(ctx context.Context, id uuid.UUID) error

	ListTheses(ctx context.Context, filter domain.ThesisFilter) ([]domain.Thesis, int64, error)
	GetThesisByID(ctx context.Context, id uuid.UUID) (domain.Thesis, error)
	CreateThesis(ctx context.Context, item domain.Thesis) (domain.Thesis, error)
	UpdateThesis(ctx context.Context, item domain.Thesis) (domain.Thesis, error)
	DeleteThesis(ctx context.Context, id uuid.UUID) error
	IncrementThesisViewCount(ctx context.Context, id uuid.UUID) error

	ListDownloads(ctx context.Context, filter domain.DownloadFilter) ([]domain.DownloadItem, int64, error)
	GetDownloadByID(ctx context.Context, id uuid.UUID) (domain.DownloadItem, error)
	CreateDownload(ctx context.Context, item domain.DownloadItem) (domain.DownloadItem, error)
	UpdateDownload(ctx context.Context, item domain.DownloadItem) (domain.DownloadItem, error)
	DeleteDownload(ctx context.Context, id uuid.UUID) error

	ListBookmarksByUser(ctx context.Context, userID uuid.UUID, itemType *domain.CatalogResourceType) ([]domain.Bookmark, error)
	CreateBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) (domain.Bookmark, error)
	DeleteBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) error
	CheckCatalogResourceExists(ctx context.Context, itemType domain.CatalogResourceType, itemID uuid.UUID) (bool, error)

	GetHomeStats(ctx context.Context) (domain.HomeStats, error)
	ListRecentCollections(ctx context.Context, limit int32) ([]domain.HomeCollectionItem, error)
	GlobalSearch(ctx context.Context, filter domain.SearchFilter) ([]domain.SearchResult, int64, error)
}

// AnnouncementReader provides published announcements for the home page.
type AnnouncementReader interface {
	ListAnnouncements(ctx context.Context, publishedOnly *bool) ([]domain.Announcement, error)
}

// CatalogService encapsulates business logic for all catalog modules, search, home, and bookmarks.
type CatalogService struct {
	repo          CatalogRepository
	announcements AnnouncementReader
	files         *FileService
}

// NewCatalogService creates a CatalogService.
func NewCatalogService(repo CatalogRepository, announcements AnnouncementReader, files *FileService) *CatalogService {
	return &CatalogService{
		repo:          repo,
		announcements: announcements,
		files:         files,
	}
}

// --- Input DTOs ---

type UpsertLibraryInput struct {
	ItemType      domain.LibraryItemType
	Title         string
	AuthorName    string
	Publisher     *string
	ISBN          *string
	ProdiID       uuid.UUID
	CourseID      *uuid.UUID
	Year          int16
	Semester      *int16
	Description   string
	ShelfLocation *string
	File          *UploadInput
}

type UpsertJournalInput struct {
	JournalType      domain.JournalType
	Title            string
	Authors          string
	PublisherJournal *string
	ProdiID          uuid.UUID
	Year             int16
	VolumeIssue      *string
	DOI              *string
	ExternalURL      *string
	Abstract         string
	Keywords         string
	File             *UploadInput
}

type UpsertThesisInput struct {
	Title          string
	AuthorName     string
	NIM            string
	ProdiID        uuid.UUID
	GraduationYear int16
	Supervisor1    string
	Supervisor2    *string
	Abstract       string
	Keywords       string
	IsDownloadable *bool
	File           *UploadInput
}

type UpsertDownloadInput struct {
	Category     domain.DownloadCategory
	Title        string
	Description  string
	VersionLabel *string
	File         *UploadInput
}

// --- Library ---

func (s *CatalogService) ListLibraryItems(ctx context.Context, filter domain.LibraryFilter) ([]domain.LibraryItem, int64, error) {
	return s.repo.ListLibraryItems(ctx, filter)
}

func (s *CatalogService) GetLibraryItem(ctx context.Context, id uuid.UUID) (domain.LibraryItem, error) {
	item, err := s.repo.GetLibraryItemByID(ctx, id)
	if err != nil {
		return domain.LibraryItem{}, err
	}
	if err := s.repo.IncrementLibraryViewCount(ctx, id); err != nil {
		return domain.LibraryItem{}, err
	}
	item.ViewCount++
	return item, nil
}

func (s *CatalogService) CreateLibraryItem(ctx context.Context, actorID uuid.UUID, actorRole domain.Role, in UpsertLibraryInput) (domain.LibraryItem, error) {
	if actorRole == domain.RoleDosen && in.ItemType != domain.LibraryTypeTeachingMaterial {
		return domain.LibraryItem{}, domain.ErrForbidden
	}
	if err := validateLibraryInput(in); err != nil {
		return domain.LibraryItem{}, err
	}

	item := domain.LibraryItem{
		ItemType:      in.ItemType,
		Title:         strings.TrimSpace(in.Title),
		AuthorName:    strings.TrimSpace(in.AuthorName),
		Publisher:     trimPtr(in.Publisher),
		ISBN:          trimPtr(in.ISBN),
		ProdiID:       in.ProdiID,
		CourseID:      in.CourseID,
		Year:          in.Year,
		Semester:      in.Semester,
		Description:   strings.TrimSpace(in.Description),
		ShelfLocation: trimPtr(in.ShelfLocation),
		CreatedBy:     actorID,
	}

	var storedPath string
	if in.File != nil {
		isLarge := in.ItemType == domain.LibraryTypeBook
		allowOffice := in.ItemType == domain.LibraryTypeTeachingMaterial
		stored, err := s.files.ValidateAndStoreUpload(ctx, "library", *in.File, allowOffice, isLarge)
		if err != nil {
			return domain.LibraryItem{}, err
		}
		storedPath = stored.RelativePath
		item.FilePath = stored.RelativePath
		item.OriginalFilename = &stored.OriginalFilename
		item.FileMime = &stored.FileMime
		item.FileSize = &stored.FileSize
	}

	created, err := s.repo.CreateLibraryItem(ctx, item)
	if err != nil {
		if storedPath != "" {
			s.cleanupStoredFile(ctx, storedPath, "create_library_rollback")
		}
		return domain.LibraryItem{}, err
	}
	return created, nil
}

func (s *CatalogService) UpdateLibraryItem(ctx context.Context, id uuid.UUID, actorID uuid.UUID, actorRole domain.Role, in UpsertLibraryInput) (domain.LibraryItem, error) {
	existing, err := s.repo.GetLibraryItemByID(ctx, id)
	if err != nil {
		return domain.LibraryItem{}, err
	}

	if actorRole == domain.RoleDosen {
		if existing.ItemType != domain.LibraryTypeTeachingMaterial || existing.CreatedBy != actorID || in.ItemType != domain.LibraryTypeTeachingMaterial {
			return domain.LibraryItem{}, domain.ErrForbidden
		}
	}

	if err := validateLibraryInput(in); err != nil {
		return domain.LibraryItem{}, err
	}

	oldFilePath := existing.FilePath
	updatedItem := domain.LibraryItem{
		ID:               existing.ID,
		ItemType:         in.ItemType,
		Title:            strings.TrimSpace(in.Title),
		AuthorName:       strings.TrimSpace(in.AuthorName),
		Publisher:        trimPtr(in.Publisher),
		ISBN:             trimPtr(in.ISBN),
		ProdiID:          in.ProdiID,
		CourseID:         in.CourseID,
		Year:             in.Year,
		Semester:         in.Semester,
		Description:      strings.TrimSpace(in.Description),
		ShelfLocation:    trimPtr(in.ShelfLocation),
		FilePath:         existing.FilePath,
		OriginalFilename: existing.OriginalFilename,
		FileMime:         existing.FileMime,
		FileSize:         existing.FileSize,
	}

	var newFilePath string
	if in.File != nil {
		isLarge := in.ItemType == domain.LibraryTypeBook
		allowOffice := in.ItemType == domain.LibraryTypeTeachingMaterial
		stored, err := s.files.ValidateAndStoreUpload(ctx, "library", *in.File, allowOffice, isLarge)
		if err != nil {
			return domain.LibraryItem{}, err
		}
		newFilePath = stored.RelativePath
		updatedItem.FilePath = stored.RelativePath
		updatedItem.OriginalFilename = &stored.OriginalFilename
		updatedItem.FileMime = &stored.FileMime
		updatedItem.FileSize = &stored.FileSize
	}

	updated, err := s.repo.UpdateLibraryItem(ctx, updatedItem)
	if err != nil {
		if newFilePath != "" {
			s.cleanupStoredFile(ctx, newFilePath, "update_library_rollback")
		}
		return domain.LibraryItem{}, err
	}

	if newFilePath != "" && oldFilePath != "" {
		s.cleanupStoredFile(ctx, oldFilePath, "update_library_replace")
	}
	return updated, nil
}

func (s *CatalogService) DeleteLibraryItem(ctx context.Context, id uuid.UUID, actorID uuid.UUID, actorRole domain.Role) error {
	existing, err := s.repo.GetLibraryItemByID(ctx, id)
	if err != nil {
		return err
	}

	if actorRole == domain.RoleDosen {
		if existing.ItemType != domain.LibraryTypeTeachingMaterial || existing.CreatedBy != actorID {
			return domain.ErrForbidden
		}
	}

	if err := s.repo.DeleteLibraryItem(ctx, id); err != nil {
		return err
	}
	if existing.FilePath != "" {
		s.cleanupStoredFile(ctx, existing.FilePath, "delete_library")
	}
	return nil
}

func validateLibraryInput(in UpsertLibraryInput) error {
	var details []domain.FieldError
	if in.ItemType != domain.LibraryTypeBook && in.ItemType != domain.LibraryTypeTeachingMaterial {
		details = append(details, domain.FieldError{Field: "item_type", Message: "Tipe item harus book atau teaching_material"})
	}
	if strings.TrimSpace(in.Title) == "" {
		details = append(details, domain.FieldError{Field: "title", Message: "Judul wajib diisi"})
	}
	if strings.TrimSpace(in.AuthorName) == "" {
		details = append(details, domain.FieldError{Field: "author_name", Message: "Nama penulis atau dosen pengampu wajib diisi"})
	}
	if in.ProdiID == uuid.Nil {
		details = append(details, domain.FieldError{Field: "prodi_id", Message: "Program studi wajib dipilih"})
	}
	if in.Year < 1900 || in.Year > 2100 {
		details = append(details, domain.FieldError{Field: "year", Message: "Tahun tidak valid"})
	}
	if in.ItemType == domain.LibraryTypeTeachingMaterial && (in.CourseID == nil || *in.CourseID == uuid.Nil) {
		details = append(details, domain.FieldError{Field: "course_id", Message: "Mata kuliah wajib dipilih untuk bahan ajar"})
	}
	if in.Semester != nil && (*in.Semester < 1 || *in.Semester > 14) {
		details = append(details, domain.FieldError{Field: "semester", Message: "Semester harus di antara 1 sampai 14"})
	}
	if len(details) > 0 {
		return &domain.ValidationError{Message: "Data koleksi perpustakaan tidak valid.", Details: details}
	}
	return nil
}

// --- Journals ---

func (s *CatalogService) ListJournals(ctx context.Context, filter domain.JournalFilter) ([]domain.Journal, int64, error) {
	return s.repo.ListJournals(ctx, filter)
}

func (s *CatalogService) GetJournal(ctx context.Context, id uuid.UUID) (domain.Journal, error) {
	item, err := s.repo.GetJournalByID(ctx, id)
	if err != nil {
		return domain.Journal{}, err
	}
	if err := s.repo.IncrementJournalViewCount(ctx, id); err != nil {
		return domain.Journal{}, err
	}
	item.ViewCount++
	return item, nil
}

func (s *CatalogService) CreateJournal(ctx context.Context, actorID uuid.UUID, in UpsertJournalInput) (domain.Journal, error) {
	if err := validateJournalInput(in, true); err != nil {
		return domain.Journal{}, err
	}

	item := domain.Journal{
		JournalType:      in.JournalType,
		Title:            strings.TrimSpace(in.Title),
		Authors:          strings.TrimSpace(in.Authors),
		PublisherJournal: trimPtr(in.PublisherJournal),
		ProdiID:          in.ProdiID,
		Year:             in.Year,
		VolumeIssue:      trimPtr(in.VolumeIssue),
		DOI:              trimPtr(in.DOI),
		ExternalURL:      trimPtr(in.ExternalURL),
		Abstract:         strings.TrimSpace(in.Abstract),
		Keywords:         strings.TrimSpace(in.Keywords),
		CreatedBy:        actorID,
	}

	var storedPath string
	if in.JournalType == domain.JournalTypeInternalStudent && in.File != nil {
		stored, err := s.files.ValidateAndStoreUpload(ctx, "journal", *in.File, false, false)
		if err != nil {
			return domain.Journal{}, err
		}
		storedPath = stored.RelativePath
		item.FilePath = stored.RelativePath
		item.OriginalFilename = &stored.OriginalFilename
		item.FileMime = &stored.FileMime
		item.FileSize = &stored.FileSize
	}

	created, err := s.repo.CreateJournal(ctx, item)
	if err != nil {
		if storedPath != "" {
			s.cleanupStoredFile(ctx, storedPath, "create_journal_rollback")
		}
		return domain.Journal{}, err
	}
	return created, nil
}

func (s *CatalogService) UpdateJournal(ctx context.Context, id uuid.UUID, actorID uuid.UUID, actorRole domain.Role, in UpsertJournalInput) (domain.Journal, error) {
	existing, err := s.repo.GetJournalByID(ctx, id)
	if err != nil {
		return domain.Journal{}, err
	}
	if actorRole == domain.RoleDosen && existing.CreatedBy != actorID {
		return domain.Journal{}, domain.ErrForbidden
	}

	requireFile := in.JournalType == domain.JournalTypeInternalStudent && existing.FilePath == ""
	if err := validateJournalInput(in, requireFile); err != nil {
		return domain.Journal{}, err
	}

	oldFilePath := existing.FilePath
	updatedItem := domain.Journal{
		ID:               existing.ID,
		JournalType:      in.JournalType,
		Title:            strings.TrimSpace(in.Title),
		Authors:          strings.TrimSpace(in.Authors),
		PublisherJournal: trimPtr(in.PublisherJournal),
		ProdiID:          in.ProdiID,
		Year:             in.Year,
		VolumeIssue:      trimPtr(in.VolumeIssue),
		DOI:              trimPtr(in.DOI),
		ExternalURL:      trimPtr(in.ExternalURL),
		Abstract:         strings.TrimSpace(in.Abstract),
		Keywords:         strings.TrimSpace(in.Keywords),
		FilePath:         existing.FilePath,
		OriginalFilename: existing.OriginalFilename,
		FileMime:         existing.FileMime,
		FileSize:         existing.FileSize,
	}

	var newFilePath string
	if in.JournalType == domain.JournalTypeInternalStudent && in.File != nil {
		stored, err := s.files.ValidateAndStoreUpload(ctx, "journal", *in.File, false, false)
		if err != nil {
			return domain.Journal{}, err
		}
		newFilePath = stored.RelativePath
		updatedItem.FilePath = stored.RelativePath
		updatedItem.OriginalFilename = &stored.OriginalFilename
		updatedItem.FileMime = &stored.FileMime
		updatedItem.FileSize = &stored.FileSize
	} else if in.JournalType == domain.JournalTypeExternal {
		updatedItem.FilePath = ""
		updatedItem.OriginalFilename = nil
		updatedItem.FileMime = nil
		updatedItem.FileSize = nil
	}

	updated, err := s.repo.UpdateJournal(ctx, updatedItem)
	if err != nil {
		if newFilePath != "" {
			s.cleanupStoredFile(ctx, newFilePath, "update_journal_rollback")
		}
		return domain.Journal{}, err
	}

	if (newFilePath != "" || in.JournalType == domain.JournalTypeExternal) && oldFilePath != "" {
		s.cleanupStoredFile(ctx, oldFilePath, "update_journal_replace")
	}
	return updated, nil
}

func (s *CatalogService) DeleteJournal(ctx context.Context, id uuid.UUID, actorID uuid.UUID, actorRole domain.Role) error {
	existing, err := s.repo.GetJournalByID(ctx, id)
	if err != nil {
		return err
	}
	if actorRole == domain.RoleDosen && existing.CreatedBy != actorID {
		return domain.ErrForbidden
	}

	if err := s.repo.DeleteJournal(ctx, id); err != nil {
		return err
	}
	if existing.FilePath != "" {
		s.cleanupStoredFile(ctx, existing.FilePath, "delete_journal")
	}
	return nil
}

func (s *CatalogService) RecordExternalClick(ctx context.Context, id uuid.UUID) (string, error) {
	item, err := s.repo.GetJournalByID(ctx, id)
	if err != nil {
		return "", err
	}
	if item.JournalType != domain.JournalTypeExternal {
		return "", &domain.ValidationError{
			Message: "Jurnal ini bukan jurnal eksternal.",
			Details: []domain.FieldError{{Field: "journal_type", Message: "Hanya jurnal eksternal yang memiliki tautan keluar"}},
		}
	}

	target := ""
	if item.ExternalURL != nil && strings.TrimSpace(*item.ExternalURL) != "" {
		target = strings.TrimSpace(*item.ExternalURL)
	} else if item.DOI != nil && strings.TrimSpace(*item.DOI) != "" {
		target = "https://doi.org/" + strings.TrimSpace(*item.DOI)
	}
	if target == "" {
		return "", domain.ErrNotFound
	}

	if err := s.repo.IncrementJournalDownloadCount(ctx, id); err != nil {
		return "", err
	}
	return target, nil
}

func validateJournalInput(in UpsertJournalInput, requireFile bool) error {
	var details []domain.FieldError
	if in.JournalType != domain.JournalTypeInternalStudent && in.JournalType != domain.JournalTypeExternal {
		details = append(details, domain.FieldError{Field: "journal_type", Message: "Tipe jurnal harus internal_student atau external"})
	}
	if strings.TrimSpace(in.Title) == "" {
		details = append(details, domain.FieldError{Field: "title", Message: "Judul jurnal wajib diisi"})
	}
	if strings.TrimSpace(in.Authors) == "" {
		details = append(details, domain.FieldError{Field: "authors", Message: "Penulis wajib diisi"})
	}
	if in.ProdiID == uuid.Nil {
		details = append(details, domain.FieldError{Field: "prodi_id", Message: "Program studi wajib dipilih"})
	}
	if in.Year < 1900 || in.Year > 2100 {
		details = append(details, domain.FieldError{Field: "year", Message: "Tahun publikasi tidak valid"})
	}

	switch in.JournalType {
	case domain.JournalTypeInternalStudent:
		if requireFile && in.File == nil {
			details = append(details, domain.FieldError{Field: "file", Message: "File PDF wajib diunggah untuk jurnal internal mahasiswa"})
		}
	case domain.JournalTypeExternal:
		extURL := derefString(in.ExternalURL, "")
		doi := derefString(in.DOI, "")
		if strings.TrimSpace(extURL) == "" && strings.TrimSpace(doi) == "" {
			details = append(details, domain.FieldError{Field: "external_url", Message: "URL eksternal atau DOI wajib diisi untuk jurnal eksternal"})
		}
		if strings.TrimSpace(extURL) != "" && !isValidHTTPURL(extURL) {
			details = append(details, domain.FieldError{Field: "external_url", Message: "URL eksternal harus diawali http:// atau https://"})
		}
	}

	if len(details) > 0 {
		return &domain.ValidationError{Message: "Data jurnal tidak valid.", Details: details}
	}
	return nil
}

// --- Theses ---

func (s *CatalogService) ListTheses(ctx context.Context, filter domain.ThesisFilter) ([]domain.Thesis, int64, error) {
	return s.repo.ListTheses(ctx, filter)
}

func (s *CatalogService) GetThesis(ctx context.Context, id uuid.UUID) (domain.Thesis, error) {
	item, err := s.repo.GetThesisByID(ctx, id)
	if err != nil {
		return domain.Thesis{}, err
	}
	if err := s.repo.IncrementThesisViewCount(ctx, id); err != nil {
		return domain.Thesis{}, err
	}
	item.ViewCount++
	return item, nil
}

func (s *CatalogService) CreateThesis(ctx context.Context, actorID uuid.UUID, in UpsertThesisInput) (domain.Thesis, error) {
	if err := validateThesisInput(in, true); err != nil {
		return domain.Thesis{}, err
	}

	stored, err := s.files.ValidateAndStoreUpload(ctx, "thesis", *in.File, false, true)
	if err != nil {
		return domain.Thesis{}, err
	}

	isDownloadable := false
	if in.IsDownloadable != nil {
		isDownloadable = *in.IsDownloadable
	}

	item := domain.Thesis{
		Title:            strings.TrimSpace(in.Title),
		AuthorName:       strings.TrimSpace(in.AuthorName),
		NIM:              strings.TrimSpace(in.NIM),
		ProdiID:          in.ProdiID,
		GraduationYear:   in.GraduationYear,
		Supervisor1:      strings.TrimSpace(in.Supervisor1),
		Supervisor2:      trimPtr(in.Supervisor2),
		Abstract:         strings.TrimSpace(in.Abstract),
		Keywords:         strings.TrimSpace(in.Keywords),
		IsDownloadable:   isDownloadable,
		FilePath:         stored.RelativePath,
		OriginalFilename: stored.OriginalFilename,
		FileMime:         stored.FileMime,
		FileSize:         stored.FileSize,
		CreatedBy:        actorID,
	}

	created, err := s.repo.CreateThesis(ctx, item)
	if err != nil {
		s.cleanupStoredFile(ctx, stored.RelativePath, "create_thesis_rollback")
		return domain.Thesis{}, err
	}
	return created, nil
}

func (s *CatalogService) UpdateThesis(ctx context.Context, id uuid.UUID, in UpsertThesisInput) (domain.Thesis, error) {
	existing, err := s.repo.GetThesisByID(ctx, id)
	if err != nil {
		return domain.Thesis{}, err
	}
	if err := validateThesisInput(in, false); err != nil {
		return domain.Thesis{}, err
	}

	isDownloadable := existing.IsDownloadable
	if in.IsDownloadable != nil {
		isDownloadable = *in.IsDownloadable
	}

	oldFilePath := existing.FilePath
	updatedItem := domain.Thesis{
		ID:               existing.ID,
		Title:            strings.TrimSpace(in.Title),
		AuthorName:       strings.TrimSpace(in.AuthorName),
		NIM:              strings.TrimSpace(in.NIM),
		ProdiID:          in.ProdiID,
		GraduationYear:   in.GraduationYear,
		Supervisor1:      strings.TrimSpace(in.Supervisor1),
		Supervisor2:      trimPtr(in.Supervisor2),
		Abstract:         strings.TrimSpace(in.Abstract),
		Keywords:         strings.TrimSpace(in.Keywords),
		IsDownloadable:   isDownloadable,
		FilePath:         existing.FilePath,
		OriginalFilename: existing.OriginalFilename,
		FileMime:         existing.FileMime,
		FileSize:         existing.FileSize,
	}

	var newFilePath string
	if in.File != nil {
		stored, err := s.files.ValidateAndStoreUpload(ctx, "thesis", *in.File, false, true)
		if err != nil {
			return domain.Thesis{}, err
		}
		newFilePath = stored.RelativePath
		updatedItem.FilePath = stored.RelativePath
		updatedItem.OriginalFilename = stored.OriginalFilename
		updatedItem.FileMime = stored.FileMime
		updatedItem.FileSize = stored.FileSize
	}

	updated, err := s.repo.UpdateThesis(ctx, updatedItem)
	if err != nil {
		if newFilePath != "" {
			s.cleanupStoredFile(ctx, newFilePath, "update_thesis_rollback")
		}
		return domain.Thesis{}, err
	}
	if newFilePath != "" && oldFilePath != "" {
		s.cleanupStoredFile(ctx, oldFilePath, "update_thesis_replace")
	}
	return updated, nil
}

func (s *CatalogService) DeleteThesis(ctx context.Context, id uuid.UUID) error {
	existing, err := s.repo.GetThesisByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteThesis(ctx, id); err != nil {
		return err
	}
	if existing.FilePath != "" {
		s.cleanupStoredFile(ctx, existing.FilePath, "delete_thesis")
	}
	return nil
}

func validateThesisInput(in UpsertThesisInput, requireFile bool) error {
	var details []domain.FieldError
	if strings.TrimSpace(in.Title) == "" {
		details = append(details, domain.FieldError{Field: "title", Message: "Judul skripsi wajib diisi"})
	}
	if strings.TrimSpace(in.AuthorName) == "" {
		details = append(details, domain.FieldError{Field: "author_name", Message: "Nama penulis wajib diisi"})
	}
	if strings.TrimSpace(in.NIM) == "" {
		details = append(details, domain.FieldError{Field: "nim", Message: "NIM penulis wajib diisi"})
	}
	if in.ProdiID == uuid.Nil {
		details = append(details, domain.FieldError{Field: "prodi_id", Message: "Program studi wajib dipilih"})
	}
	if in.GraduationYear < 1900 || in.GraduationYear > 2100 {
		details = append(details, domain.FieldError{Field: "graduation_year", Message: "Tahun lulus tidak valid"})
	}
	if strings.TrimSpace(in.Supervisor1) == "" {
		details = append(details, domain.FieldError{Field: "supervisor_1", Message: "Dosen pembimbing 1 wajib diisi"})
	}
	if requireFile && in.File == nil {
		details = append(details, domain.FieldError{Field: "file", Message: "File PDF skripsi wajib diunggah"})
	}
	if len(details) > 0 {
		return &domain.ValidationError{Message: "Data skripsi tidak valid.", Details: details}
	}
	return nil
}

// --- Downloads ---

func (s *CatalogService) ListDownloads(ctx context.Context, filter domain.DownloadFilter) ([]domain.DownloadItem, int64, error) {
	return s.repo.ListDownloads(ctx, filter)
}

func (s *CatalogService) GetDownload(ctx context.Context, id uuid.UUID) (domain.DownloadItem, error) {
	return s.repo.GetDownloadByID(ctx, id)
}

func (s *CatalogService) CreateDownload(ctx context.Context, actorID uuid.UUID, in UpsertDownloadInput) (domain.DownloadItem, error) {
	if err := validateDownloadInput(in, true); err != nil {
		return domain.DownloadItem{}, err
	}

	stored, err := s.files.ValidateAndStoreUpload(ctx, "download", *in.File, true, false)
	if err != nil {
		return domain.DownloadItem{}, err
	}

	item := domain.DownloadItem{
		Category:         in.Category,
		Title:            strings.TrimSpace(in.Title),
		Description:      strings.TrimSpace(in.Description),
		VersionLabel:     trimPtr(in.VersionLabel),
		FilePath:         stored.RelativePath,
		OriginalFilename: stored.OriginalFilename,
		FileMime:         stored.FileMime,
		FileSize:         stored.FileSize,
		CreatedBy:        actorID,
	}

	created, err := s.repo.CreateDownload(ctx, item)
	if err != nil {
		s.cleanupStoredFile(ctx, stored.RelativePath, "create_download_rollback")
		return domain.DownloadItem{}, err
	}
	return created, nil
}

func (s *CatalogService) UpdateDownload(ctx context.Context, id uuid.UUID, in UpsertDownloadInput) (domain.DownloadItem, error) {
	existing, err := s.repo.GetDownloadByID(ctx, id)
	if err != nil {
		return domain.DownloadItem{}, err
	}
	if err := validateDownloadInput(in, false); err != nil {
		return domain.DownloadItem{}, err
	}

	oldFilePath := existing.FilePath
	updatedItem := domain.DownloadItem{
		ID:               existing.ID,
		Category:         in.Category,
		Title:            strings.TrimSpace(in.Title),
		Description:      strings.TrimSpace(in.Description),
		VersionLabel:     trimPtr(in.VersionLabel),
		FilePath:         existing.FilePath,
		OriginalFilename: existing.OriginalFilename,
		FileMime:         existing.FileMime,
		FileSize:         existing.FileSize,
	}

	var newFilePath string
	if in.File != nil {
		stored, err := s.files.ValidateAndStoreUpload(ctx, "download", *in.File, true, false)
		if err != nil {
			return domain.DownloadItem{}, err
		}
		newFilePath = stored.RelativePath
		updatedItem.FilePath = stored.RelativePath
		updatedItem.OriginalFilename = stored.OriginalFilename
		updatedItem.FileMime = stored.FileMime
		updatedItem.FileSize = stored.FileSize
	}

	updated, err := s.repo.UpdateDownload(ctx, updatedItem)
	if err != nil {
		if newFilePath != "" {
			s.cleanupStoredFile(ctx, newFilePath, "update_download_rollback")
		}
		return domain.DownloadItem{}, err
	}
	if newFilePath != "" && oldFilePath != "" {
		s.cleanupStoredFile(ctx, oldFilePath, "update_download_replace")
	}
	return updated, nil
}

func (s *CatalogService) DeleteDownload(ctx context.Context, id uuid.UUID) error {
	existing, err := s.repo.GetDownloadByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteDownload(ctx, id); err != nil {
		return err
	}
	if existing.FilePath != "" {
		s.cleanupStoredFile(ctx, existing.FilePath, "delete_download")
	}
	return nil
}

func validateDownloadInput(in UpsertDownloadInput, requireFile bool) error {
	var details []domain.FieldError
	switch in.Category {
	case domain.DownloadCategoryTemplate, domain.DownloadCategoryGuideline, domain.DownloadCategoryForm, domain.DownloadCategoryCalendar:
	default:
		details = append(details, domain.FieldError{Field: "category", Message: "Kategori harus template, guideline, form, atau calendar"})
	}
	if strings.TrimSpace(in.Title) == "" {
		details = append(details, domain.FieldError{Field: "title", Message: "Judul dokumen wajib diisi"})
	}
	if requireFile && in.File == nil {
		details = append(details, domain.FieldError{Field: "file", Message: "File dokumen wajib diunggah"})
	}
	if len(details) > 0 {
		return &domain.ValidationError{Message: "Data pusat unduhan tidak valid.", Details: details}
	}
	return nil
}

// --- Bookmarks ---

func (s *CatalogService) ListBookmarks(ctx context.Context, userID uuid.UUID, itemType *domain.CatalogResourceType) ([]domain.Bookmark, error) {
	return s.repo.ListBookmarksByUser(ctx, userID, itemType)
}

func (s *CatalogService) CreateBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) (domain.Bookmark, error) {
	if !isValidResourceType(itemType) || itemID == uuid.Nil {
		return domain.Bookmark{}, &domain.ValidationError{
			Message: "Data bookmark tidak valid.",
			Details: []domain.FieldError{{Field: "item_type", Message: "Tipe item atau ID item tidak valid"}},
		}
	}

	exists, err := s.repo.CheckCatalogResourceExists(ctx, itemType, itemID)
	if err != nil {
		return domain.Bookmark{}, err
	}
	if !exists {
		return domain.Bookmark{}, domain.ErrNotFound
	}

	return s.repo.CreateBookmark(ctx, userID, itemType, itemID)
}

func (s *CatalogService) DeleteBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) error {
	if !isValidResourceType(itemType) || itemID == uuid.Nil {
		return domain.ErrValidation
	}
	return s.repo.DeleteBookmark(ctx, userID, itemType, itemID)
}

// --- Home & Search ---

func (s *CatalogService) GetHomeData(ctx context.Context) (domain.HomeData, error) {
	stats, err := s.repo.GetHomeStats(ctx)
	if err != nil {
		return domain.HomeData{}, err
	}

	recent, err := s.repo.ListRecentCollections(ctx, 10)
	if err != nil {
		return domain.HomeData{}, err
	}

	publishedOnly := true
	announcements, err := s.announcements.ListAnnouncements(ctx, &publishedOnly)
	if err != nil {
		return domain.HomeData{}, err
	}
	if len(announcements) > 3 {
		announcements = announcements[:3]
	}

	return domain.HomeData{
		Stats:             stats,
		RecentCollections: recent,
		Announcements:     announcements,
	}, nil
}

func (s *CatalogService) GlobalSearch(ctx context.Context, filter domain.SearchFilter) ([]domain.SearchResult, int64, error) {
	if filter.Type != "" && filter.Type != "all" &&
		filter.Type != "book" && filter.Type != "teaching_material" &&
		filter.Type != "journal" && filter.Type != "thesis" && filter.Type != "download" {
		return nil, 0, domain.ErrValidation
	}
	if filter.Sort == "" {
		if strings.TrimSpace(filter.Query) != "" {
			filter.Sort = "relevance"
		} else {
			filter.Sort = "latest"
		}
	}
	return s.repo.GlobalSearch(ctx, filter)
}

// --- Helpers ---

func isValidResourceType(rt domain.CatalogResourceType) bool {
	switch rt {
	case domain.ResourceLibrary, domain.ResourceJournal, domain.ResourceThesis, domain.ResourceDownload:
		return true
	default:
		return false
	}
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *CatalogService) cleanupStoredFile(ctx context.Context, relPath, reason string) {
	if err := s.files.DeleteStoredFile(ctx, relPath); err != nil && !errors.Is(err, domain.ErrNotFound) {
		slog.WarnContext(ctx, "cleanup_stored_file_failed", "reason", reason, "path", relPath, "error", err)
	}
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
