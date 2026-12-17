package domain

import (
	"time"

	"github.com/google/uuid"
)

// Prodi represents an academic study program.
type Prodi struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Course represents a course under a study program.
type Course struct {
	ID        uuid.UUID `json:"id"`
	ProdiID   uuid.UUID `json:"prodi_id"`
	ProdiCode string    `json:"prodi_code,omitempty"`
	ProdiName string    `json:"prodi_name,omitempty"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Semester  int16     `json:"semester"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Announcement represents a campus announcement shown on the home page.
type Announcement struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	IsPublished bool      `json:"is_published"`
	CreatedBy   uuid.UUID `json:"created_by"`
	AuthorName  string    `json:"author_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LibraryItemType distinguishes books/e-books from teaching materials.
type LibraryItemType string

const (
	LibraryTypeBook             LibraryItemType = "book"
	LibraryTypeTeachingMaterial LibraryItemType = "teaching_material"
)

// LibraryItem represents a book/e-book or teaching material in the library.
type LibraryItem struct {
	ID               uuid.UUID       `json:"id"`
	ItemType         LibraryItemType `json:"item_type"`
	Title            string          `json:"title"`
	AuthorName       string          `json:"author_name"`
	Publisher        *string         `json:"publisher,omitempty"`
	ISBN             *string         `json:"isbn,omitempty"`
	ProdiID          uuid.UUID       `json:"prodi_id"`
	ProdiCode        string          `json:"prodi_code,omitempty"`
	ProdiName        string          `json:"prodi_name,omitempty"`
	CourseID         *uuid.UUID      `json:"course_id,omitempty"`
	CourseCode       *string         `json:"course_code,omitempty"`
	CourseName       *string         `json:"course_name,omitempty"`
	Year             int16           `json:"year"`
	Semester         *int16          `json:"semester,omitempty"`
	Description      string          `json:"description"`
	ShelfLocation    *string         `json:"shelf_location"`
	HasFile          bool            `json:"has_file"`
	FilePath         string          `json:"-"`
	OriginalFilename *string         `json:"original_filename,omitempty"`
	FileMime         *string         `json:"file_mime,omitempty"`
	FileSize         *int64          `json:"file_size,omitempty"`
	ViewCount        int32           `json:"view_count"`
	DownloadCount    int32           `json:"download_count"`
	CreatedBy        uuid.UUID       `json:"created_by"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// JournalType distinguishes internal student journals from external indexed journals.
type JournalType string

const (
	JournalTypeInternalStudent JournalType = "internal_student"
	JournalTypeExternal        JournalType = "external"
)

// Journal represents an academic journal article.
type Journal struct {
	ID               uuid.UUID   `json:"id"`
	JournalType      JournalType `json:"journal_type"`
	Title            string      `json:"title"`
	Authors          string      `json:"authors"`
	PublisherJournal *string     `json:"publisher_journal,omitempty"`
	ProdiID          uuid.UUID   `json:"prodi_id"`
	ProdiCode        string      `json:"prodi_code,omitempty"`
	ProdiName        string      `json:"prodi_name,omitempty"`
	Year             int16       `json:"year"`
	VolumeIssue      *string     `json:"volume_issue,omitempty"`
	DOI              *string     `json:"doi,omitempty"`
	ExternalURL      *string     `json:"external_url,omitempty"`
	Abstract         string      `json:"abstract"`
	Keywords         string      `json:"keywords"`
	HasFile          bool        `json:"has_file"`
	FilePath         string      `json:"-"`
	OriginalFilename *string     `json:"original_filename,omitempty"`
	FileMime         *string     `json:"file_mime,omitempty"`
	FileSize         *int64      `json:"file_size,omitempty"`
	ViewCount        int32       `json:"view_count"`
	DownloadCount    int32       `json:"download_count"`
	CreatedBy        uuid.UUID   `json:"created_by"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

// Thesis represents an archived undergraduate thesis.
type Thesis struct {
	ID               uuid.UUID `json:"id"`
	Title            string    `json:"title"`
	AuthorName       string    `json:"author_name"`
	NIM              string    `json:"nim"`
	ProdiID          uuid.UUID `json:"prodi_id"`
	ProdiCode        string    `json:"prodi_code,omitempty"`
	ProdiName        string    `json:"prodi_name,omitempty"`
	GraduationYear   int16     `json:"graduation_year"`
	Supervisor1      string    `json:"supervisor_1"`
	Supervisor2      *string   `json:"supervisor_2,omitempty"`
	Abstract         string    `json:"abstract"`
	Keywords         string    `json:"keywords"`
	IsDownloadable   bool      `json:"is_downloadable"`
	HasFile          bool      `json:"has_file"`
	FilePath         string    `json:"-"`
	OriginalFilename string    `json:"original_filename"`
	FileMime         string    `json:"file_mime"`
	FileSize         int64     `json:"file_size"`
	ViewCount        int32     `json:"view_count"`
	DownloadCount    int32     `json:"download_count"`
	CreatedBy        uuid.UUID `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// DownloadCategory categorizes documents in the download center.
type DownloadCategory string

const (
	DownloadCategoryTemplate  DownloadCategory = "template"
	DownloadCategoryGuideline DownloadCategory = "guideline"
	DownloadCategoryForm      DownloadCategory = "form"
	DownloadCategoryCalendar  DownloadCategory = "calendar"
)

// DownloadItem represents a document in the download center.
type DownloadItem struct {
	ID               uuid.UUID        `json:"id"`
	Category         DownloadCategory `json:"category"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	VersionLabel     *string          `json:"version_label,omitempty"`
	HasFile          bool             `json:"has_file"`
	FilePath         string           `json:"-"`
	OriginalFilename string           `json:"original_filename"`
	FileMime         string           `json:"file_mime"`
	FileSize         int64            `json:"file_size"`
	DownloadCount    int32            `json:"download_count"`
	CreatedBy        uuid.UUID        `json:"created_by"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// CatalogResourceType identifies which catalog table a bookmark or file belongs to.
type CatalogResourceType string

const (
	ResourceLibrary  CatalogResourceType = "library"
	ResourceJournal  CatalogResourceType = "journal"
	ResourceThesis   CatalogResourceType = "thesis"
	ResourceDownload CatalogResourceType = "download"
)

// Bookmark represents a user's saved catalog item.
type Bookmark struct {
	ID        uuid.UUID           `json:"id"`
	UserID    uuid.UUID           `json:"user_id,omitempty"`
	ItemType  CatalogResourceType `json:"item_type"`
	ItemID    uuid.UUID           `json:"item_id"`
	Title     string              `json:"title,omitempty"`
	Author    string              `json:"author,omitempty"`
	Year      *int16              `json:"year,omitempty"`
	ProdiName *string             `json:"prodi_name,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
}
