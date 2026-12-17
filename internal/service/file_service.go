package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/storage"
)

// FileCatalogRepository defines the catalog metadata and counter operations needed by FileService.
type FileCatalogRepository interface {
	GetLibraryItemByID(ctx context.Context, id uuid.UUID) (domain.LibraryItem, error)
	IncrementLibraryViewCount(ctx context.Context, id uuid.UUID) error
	IncrementLibraryDownloadCount(ctx context.Context, id uuid.UUID) error

	GetJournalByID(ctx context.Context, id uuid.UUID) (domain.Journal, error)
	IncrementJournalViewCount(ctx context.Context, id uuid.UUID) error
	IncrementJournalDownloadCount(ctx context.Context, id uuid.UUID) error

	GetThesisByID(ctx context.Context, id uuid.UUID) (domain.Thesis, error)
	IncrementThesisViewCount(ctx context.Context, id uuid.UUID) error
	IncrementThesisDownloadCount(ctx context.Context, id uuid.UUID) error

	GetDownloadByID(ctx context.Context, id uuid.UUID) (domain.DownloadItem, error)
	IncrementDownloadCount(ctx context.Context, id uuid.UUID) error
}

// UploadInput represents an uploaded file stream and its declared filename.
type UploadInput struct {
	Filename string
	Reader   io.Reader
}

// StoredUpload holds validated file metadata after persistence in StorageProvider.
type StoredUpload struct {
	RelativePath     string
	OriginalFilename string
	FileMime         string
	FileSize         int64
}

// FileService handles upload validation, storage orchestration, and protected file access.
type FileService struct {
	repo                   FileCatalogRepository
	storage                storage.StorageProvider
	maxThesisEbookBytes    int64
	maxDefaultUploadBytes  int64
}

// NewFileService constructs a FileService.
func NewFileService(
	repo FileCatalogRepository,
	store storage.StorageProvider,
	maxThesisEbookMB int64,
	maxDefaultMB int64,
) *FileService {
	if maxThesisEbookMB <= 0 {
		maxThesisEbookMB = 25
	}
	if maxDefaultMB <= 0 {
		maxDefaultMB = 15
	}
	return &FileService{
		repo:                  repo,
		storage:               store,
		maxThesisEbookBytes:   maxThesisEbookMB * 1024 * 1024,
		maxDefaultUploadBytes: maxDefaultMB * 1024 * 1024,
	}
}

// MaxBytesFor returns the maximum upload size in bytes for a given resource/item type.
func (s *FileService) MaxBytesFor(isLargeDoc bool) int64 {
	if isLargeDoc {
		return s.maxThesisEbookBytes
	}
	return s.maxDefaultUploadBytes
}

// ValidateAndStoreUpload validates size, magic bytes, and filename, then stores the file.
func (s *FileService) ValidateAndStoreUpload(
	ctx context.Context,
	resourceType string,
	input UploadInput,
	allowOffice bool,
	isLargeDoc bool,
) (StoredUpload, error) {
	if input.Reader == nil {
		return StoredUpload{}, fmt.Errorf("validate_upload: %w", domain.ErrValidation)
	}

	maxBytes := s.MaxBytesFor(isLargeDoc)
	limited := io.LimitReader(input.Reader, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return StoredUpload{}, fmt.Errorf("read_upload: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return StoredUpload{}, fmt.Errorf("validate_upload_size: %w", domain.ErrPayloadTooLarge)
	}
	if len(data) == 0 {
		return StoredUpload{}, fmt.Errorf("validate_upload_empty: %w", domain.ErrValidation)
	}

	ext, mimeType, err := detectAllowedFileType(data, input.Filename, allowOffice)
	if err != nil {
		return StoredUpload{}, err
	}

	safeName := SanitizeFilename(input.Filename, ext)
	stored, err := s.storage.Put(ctx, resourceType, ext, bytes.NewReader(data))
	if err != nil {
		return StoredUpload{}, fmt.Errorf("store_upload: %w", err)
	}

	return StoredUpload{
		RelativePath:     stored.RelativePath,
		OriginalFilename: safeName,
		FileMime:         mimeType,
		FileSize:         stored.Size,
	}, nil
}

// DeleteStoredFile deletes a file from storage if relPath is non-empty.
func (s *FileService) DeleteStoredFile(ctx context.Context, relPath string) error {
	if strings.TrimSpace(relPath) == "" {
		return nil
	}
	if err := s.storage.Delete(ctx, relPath); err != nil {
		return fmt.Errorf("delete_stored_file: %w", err)
	}
	return nil
}

// OpenForPreview validates that the target resource has a PDF file, increments view_count on initial request, and opens it.
func (s *FileService) OpenForPreview(
	ctx context.Context,
	resourceType domain.CatalogResourceType,
	id uuid.UUID,
	isInitialRange bool,
) (domain.FileMetadata, storage.ReadSeekCloser, os.FileInfo, error) {
	meta, err := s.getFileMetadata(ctx, resourceType, id)
	if err != nil {
		return domain.FileMetadata{}, nil, nil, err
	}

	if meta.FileMime != "application/pdf" {
		return domain.FileMetadata{}, nil, nil, &domain.BadRequestError{
			Message: "Pratinjau hanya mendukung berkas PDF. Silakan unduh berkas ini secara langsung.",
			Details: []domain.FieldError{{Field: "file_mime", Message: "Format berkas bukan PDF"}},
		}
	}

	reader, info, err := s.storage.Open(ctx, meta.FilePath)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FileMetadata{}, nil, nil, fmt.Errorf("open_preview_file: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{}, nil, nil, fmt.Errorf("open_preview_file: %w", err)
	}

	if isInitialRange {
		if err := s.incrementViewCount(ctx, resourceType, id); err != nil {
			if closeErr := reader.Close(); closeErr != nil {
				slog.ErrorContext(ctx, "close_preview_reader", "error", closeErr)
			}
			return domain.FileMetadata{}, nil, nil, err
		}
	}

	return meta, reader, info, nil
}

// OpenForDownload enforces read-only thesis protection, increments download_count, and opens the file.
func (s *FileService) OpenForDownload(
	ctx context.Context,
	resourceType domain.CatalogResourceType,
	id uuid.UUID,
	actorRole domain.Role,
) (domain.FileMetadata, storage.ReadSeekCloser, os.FileInfo, error) {
	meta, err := s.getFileMetadata(ctx, resourceType, id)
	if err != nil {
		return domain.FileMetadata{}, nil, nil, err
	}

	if resourceType == domain.ResourceThesis && !meta.IsDownloadable && actorRole == domain.RoleMahasiswa {
		return domain.FileMetadata{}, nil, nil, domain.ErrReadOnlyRestricted
	}

	reader, info, err := s.storage.Open(ctx, meta.FilePath)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FileMetadata{}, nil, nil, fmt.Errorf("open_download_file: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{}, nil, nil, fmt.Errorf("open_download_file: %w", err)
	}

	if err := s.incrementDownloadCount(ctx, resourceType, id); err != nil {
		if closeErr := reader.Close(); closeErr != nil {
			slog.ErrorContext(ctx, "close_download_reader", "error", closeErr)
		}
		return domain.FileMetadata{}, nil, nil, err
	}

	return meta, reader, info, nil
}

func (s *FileService) getFileMetadata(
	ctx context.Context,
	resourceType domain.CatalogResourceType,
	id uuid.UUID,
) (domain.FileMetadata, error) {
	switch resourceType {
	case domain.ResourceLibrary:
		item, err := s.repo.GetLibraryItemByID(ctx, id)
		if err != nil {
			return domain.FileMetadata{}, err
		}
		if !item.HasFile || item.FilePath == "" {
			return domain.FileMetadata{}, fmt.Errorf("library_file_missing: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{
			ID:               item.ID,
			ResourceType:     resourceType,
			FilePath:         item.FilePath,
			OriginalFilename: derefString(item.OriginalFilename, "document.pdf"),
			FileMime:         derefString(item.FileMime, "application/pdf"),
			FileSize:         derefInt64(item.FileSize),
			IsDownloadable:   true,
		}, nil

	case domain.ResourceJournal:
		item, err := s.repo.GetJournalByID(ctx, id)
		if err != nil {
			return domain.FileMetadata{}, err
		}
		if !item.HasFile || item.FilePath == "" {
			return domain.FileMetadata{}, fmt.Errorf("journal_file_missing: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{
			ID:               item.ID,
			ResourceType:     resourceType,
			FilePath:         item.FilePath,
			OriginalFilename: derefString(item.OriginalFilename, "journal.pdf"),
			FileMime:         derefString(item.FileMime, "application/pdf"),
			FileSize:         derefInt64(item.FileSize),
			IsDownloadable:   true,
		}, nil

	case domain.ResourceThesis:
		item, err := s.repo.GetThesisByID(ctx, id)
		if err != nil {
			return domain.FileMetadata{}, err
		}
		if item.FilePath == "" {
			return domain.FileMetadata{}, fmt.Errorf("thesis_file_missing: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{
			ID:               item.ID,
			ResourceType:     resourceType,
			FilePath:         item.FilePath,
			OriginalFilename: item.OriginalFilename,
			FileMime:         item.FileMime,
			FileSize:         item.FileSize,
			IsDownloadable:   item.IsDownloadable,
		}, nil

	case domain.ResourceDownload:
		item, err := s.repo.GetDownloadByID(ctx, id)
		if err != nil {
			return domain.FileMetadata{}, err
		}
		if item.FilePath == "" {
			return domain.FileMetadata{}, fmt.Errorf("download_file_missing: %w", domain.ErrNotFound)
		}
		return domain.FileMetadata{
			ID:               item.ID,
			ResourceType:     resourceType,
			FilePath:         item.FilePath,
			OriginalFilename: item.OriginalFilename,
			FileMime:         item.FileMime,
			FileSize:         item.FileSize,
			IsDownloadable:   true,
		}, nil

	default:
		return domain.FileMetadata{}, fmt.Errorf("invalid_resource_type: %w", domain.ErrValidation)
	}
}

func (s *FileService) incrementViewCount(ctx context.Context, resourceType domain.CatalogResourceType, id uuid.UUID) error {
	switch resourceType {
	case domain.ResourceLibrary:
		return s.repo.IncrementLibraryViewCount(ctx, id)
	case domain.ResourceJournal:
		return s.repo.IncrementJournalViewCount(ctx, id)
	case domain.ResourceThesis:
		return s.repo.IncrementThesisViewCount(ctx, id)
	case domain.ResourceDownload:
		return nil
	default:
		return domain.ErrValidation
	}
}

func (s *FileService) incrementDownloadCount(ctx context.Context, resourceType domain.CatalogResourceType, id uuid.UUID) error {
	switch resourceType {
	case domain.ResourceLibrary:
		return s.repo.IncrementLibraryDownloadCount(ctx, id)
	case domain.ResourceJournal:
		return s.repo.IncrementJournalDownloadCount(ctx, id)
	case domain.ResourceThesis:
		return s.repo.IncrementThesisDownloadCount(ctx, id)
	case domain.ResourceDownload:
		return s.repo.IncrementDownloadCount(ctx, id)
	default:
		return domain.ErrValidation
	}
}

func detectAllowedFileType(data []byte, filename string, allowOffice bool) (ext string, mimeType string, err error) {
	lowerExt := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		if lowerExt != "" && lowerExt != "pdf" {
			return "", "", fmt.Errorf("pdf_extension_mismatch: %w", domain.ErrValidation)
		}
		return "pdf", "application/pdf", nil
	}

	if allowOffice && isZipMagic(data) {
		if isValidOOXML(data, lowerExt) {
			switch lowerExt {
			case "docx":
				return "docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil
			case "pptx":
				return "pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation", nil
			case "xlsx":
				return "xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
			}
		}
	}

	return "", "", fmt.Errorf("unsupported_file_type: %w", domain.ErrValidation)
}

func isZipMagic(data []byte) bool {
	return len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 0x03 && data[3] == 0x04
}

func isValidOOXML(data []byte, ext string) bool {
	var requiredPrefix string
	switch ext {
	case "docx":
		requiredPrefix = "word/"
	case "pptx":
		requiredPrefix = "ppt/"
	case "xlsx":
		requiredPrefix = "xl/"
	default:
		return false
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}

	hasContentTypes := false
	hasTargetDir := false
	for _, f := range zr.File {
		if f.Name == "[Content_Types].xml" {
			hasContentTypes = true
		}
		if strings.HasPrefix(f.Name, requiredPrefix) {
			hasTargetDir = true
		}
		if hasContentTypes && hasTargetDir {
			return true
		}
	}
	return false
}

// SanitizeFilename strips unsafe path/control characters and ensures a clean filename.
func SanitizeFilename(rawName, fallbackExt string) string {
	base := filepath.Base(strings.TrimSpace(rawName))
	if base == "." || base == "/" || base == "" {
		return "document." + fallbackExt
	}

	var b strings.Builder
	b.Grow(len(base))
	for _, r := range base {
		if r > unicode.MaxASCII || unicode.IsControl(r) || r == '"' || r == '\\' || r == '/' {
			b.WriteByte('_')
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' || r == ' ' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}

	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" || cleaned == "." || cleaned == ".." {
		cleaned = "document." + fallbackExt
	}
	if len(cleaned) > 255 {
		cleaned = cleaned[:255]
	}
	return cleaned
}

func derefString(p *string, fallback string) string {
	if p == nil || *p == "" {
		return fallback
	}
	return *p
}

func derefInt64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
