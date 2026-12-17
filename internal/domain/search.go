package domain

import (
	"time"

	"github.com/google/uuid"
)

// LibraryFilter holds query filters for listing library items.
type LibraryFilter struct {
	ItemType *LibraryItemType
	ProdiID  *uuid.UUID
	CourseID *uuid.UUID
	Year     *int16
	HasEbook *bool
	Query    string
	Sort     string
	Page     int
	PerPage  int
}

// JournalFilter holds query filters for listing journals.
type JournalFilter struct {
	JournalType *JournalType
	ProdiID     *uuid.UUID
	Year        *int16
	Query       string
	Sort        string
	Page        int
	PerPage     int
}

// ThesisFilter holds query filters for listing theses.
type ThesisFilter struct {
	ProdiID        *uuid.UUID
	GraduationYear *int16
	Query          string
	Sort           string
	Page           int
	PerPage        int
}

// DownloadFilter holds query filters for listing download center items.
type DownloadFilter struct {
	Category *DownloadCategory
	Query    string
	Sort     string
	Page     int
	PerPage  int
}

// SearchFilter holds query filters for global cross-catalog search.
type SearchFilter struct {
	Query   string
	Type    string // all | book | teaching_material | journal | thesis | download
	ProdiID *uuid.UUID
	Year    *int16
	Sort    string
	Page    int
	PerPage int
}

// SearchResult represents a unified item returned by GET /api/v1/search.
type SearchResult struct {
	ID             uuid.UUID `json:"id"`
	ResourceType   string    `json:"resource_type"`
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	Year           int16     `json:"year"`
	ProdiName      *string   `json:"prodi_name,omitempty"`
	Snippet        string    `json:"snippet"`
	IsDownloadable bool      `json:"is_downloadable"`
	ViewCount      int32     `json:"view_count"`
	DownloadCount  int32     `json:"download_count"`
	CreatedAt      time.Time `json:"created_at"`
}

// HomeStats holds aggregate catalog counts for the home page.
type HomeStats struct {
	TotalBooks             int64 `json:"total_books"`
	TotalTeachingMaterials int64 `json:"total_teaching_materials"`
	TotalJournals          int64 `json:"total_journals"`
	TotalTheses            int64 `json:"total_theses"`
	TotalDownloads         int64 `json:"total_downloads"`
}

// HomeCollectionItem represents a recent item shown on the home page.
type HomeCollectionItem struct {
	ID             uuid.UUID `json:"id"`
	ResourceType   string    `json:"resource_type"`
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	Year           int16     `json:"year"`
	ProdiName      *string   `json:"prodi_name,omitempty"`
	IsDownloadable bool      `json:"is_downloadable"`
	CreatedAt      time.Time `json:"created_at"`
}

// HomeData is the payload returned by GET /api/v1/home.
type HomeData struct {
	Stats             HomeStats            `json:"stats"`
	RecentCollections []HomeCollectionItem `json:"recent_collections"`
	Announcements     []Announcement       `json:"announcements"`
}

// FileMetadata holds file metadata needed for streaming and protected download.
type FileMetadata struct {
	ID               uuid.UUID
	ResourceType     CatalogResourceType
	FilePath         string
	OriginalFilename string
	FileMime         string
	FileSize         int64
	IsDownloadable   bool
}
