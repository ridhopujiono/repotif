package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/repository/db"
)

// CatalogRepository implements catalog persistence using PostgreSQL and sqlc.
type CatalogRepository struct {
	q *db.Queries
}

// NewCatalogRepository creates a CatalogRepository backed by sqlc Queries.
func NewCatalogRepository(q *db.Queries) *CatalogRepository {
	return &CatalogRepository{q: q}
}

func paginationOffsetLimit(page, perPage int) (int32, int32) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	limit := int32(perPage)
	offset := int32((page - 1) * perPage)
	return limit, offset
}

// --- Library Items ---

// ListLibraryItems returns paginated library items matching filter and total count.
func (r *CatalogRepository) ListLibraryItems(ctx context.Context, filter domain.LibraryFilter) ([]domain.LibraryItem, int64, error) {
	var itemType db.NullLibraryItemType
	if filter.ItemType != nil {
		itemType = db.NullLibraryItemType{
			LibraryItemType: db.LibraryItemType(*filter.ItemType),
			Valid:           true,
		}
	}

	prodiID := toPgUUID(filter.ProdiID)
	courseID := toPgUUID(filter.CourseID)
	year := toPgInt2(filter.Year)
	hasEbook := toPgBool(filter.HasEbook)
	q := toPgTextNonEmpty(filter.Query)

	total, err := r.q.CountLibraryItems(ctx, db.CountLibraryItemsParams{
		ItemType: itemType,
		ProdiID:  prodiID,
		CourseID: courseID,
		Year:     year,
		HasEbook: hasEbook,
		Q:        q,
	})
	if err != nil {
		return nil, 0, mapDBError("count_library_items", err)
	}

	limit, offset := paginationOffsetLimit(filter.Page, filter.PerPage)
	rows, err := r.q.ListLibraryItems(ctx, db.ListLibraryItemsParams{
		Limit:    limit,
		Offset:   offset,
		ItemType: itemType,
		ProdiID:  prodiID,
		CourseID: courseID,
		Year:     year,
		HasEbook: hasEbook,
		Q:        q,
		Sort:     filter.Sort,
	})
	if err != nil {
		return nil, 0, mapDBError("list_library_items", err)
	}

	items := make([]domain.LibraryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.LibraryItem{
			ID:               row.ID,
			ItemType:         domain.LibraryItemType(row.ItemType),
			Title:            row.Title,
			AuthorName:       row.AuthorName,
			Publisher:        fromPgText(row.Publisher),
			ISBN:             fromPgText(row.Isbn),
			ProdiID:          row.ProdiID,
			ProdiCode:        row.ProdiCode,
			ProdiName:        row.ProdiName,
			CourseID:         fromPgUUID(row.CourseID),
			CourseCode:       fromPgText(row.CourseCode),
			CourseName:       fromPgText(row.CourseName),
			Year:             row.Year,
			Semester:         fromPgInt2(row.Semester),
			Description:      row.Description,
			ShelfLocation:    fromPgText(row.ShelfLocation),
			HasFile:          row.HasFile,
			FilePath:         fromPgTextVal(row.FilePath),
			OriginalFilename: fromPgText(row.OriginalFilename),
			FileMime:         fromPgText(row.FileMime),
			FileSize:         fromPgInt8(row.FileSize),
			ViewCount:        row.ViewCount,
			DownloadCount:    row.DownloadCount,
			CreatedBy:        row.CreatedBy,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, total, nil
}

// GetLibraryItemByID returns a single library item by ID.
func (r *CatalogRepository) GetLibraryItemByID(ctx context.Context, id uuid.UUID) (domain.LibraryItem, error) {
	row, err := r.q.GetLibraryItemByID(ctx, id)
	if err != nil {
		return domain.LibraryItem{}, mapDBError("get_library_item_by_id", err)
	}

	return domain.LibraryItem{
		ID:               row.ID,
		ItemType:         domain.LibraryItemType(row.ItemType),
		Title:            row.Title,
		AuthorName:       row.AuthorName,
		Publisher:        fromPgText(row.Publisher),
		ISBN:             fromPgText(row.Isbn),
		ProdiID:          row.ProdiID,
		ProdiCode:        row.ProdiCode,
		ProdiName:        row.ProdiName,
		CourseID:         fromPgUUID(row.CourseID),
		CourseCode:       fromPgText(row.CourseCode),
		CourseName:       fromPgText(row.CourseName),
		Year:             row.Year,
		Semester:         fromPgInt2(row.Semester),
		Description:      row.Description,
		ShelfLocation:    fromPgText(row.ShelfLocation),
		HasFile:          row.HasFile,
		FilePath:         fromPgTextVal(row.FilePath),
		OriginalFilename: fromPgText(row.OriginalFilename),
		FileMime:         fromPgText(row.FileMime),
		FileSize:         fromPgInt8(row.FileSize),
		ViewCount:        row.ViewCount,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// CreateLibraryItem inserts a new library item and returns the created record.
func (r *CatalogRepository) CreateLibraryItem(ctx context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	var filePath *string
	if item.FilePath != "" {
		filePath = &item.FilePath
	}

	row, err := r.q.CreateLibraryItem(ctx, db.CreateLibraryItemParams{
		ItemType:         db.LibraryItemType(item.ItemType),
		Title:            item.Title,
		AuthorName:       item.AuthorName,
		Publisher:        toPgText(item.Publisher),
		Isbn:             toPgText(item.ISBN),
		ProdiID:          item.ProdiID,
		CourseID:         toPgUUID(item.CourseID),
		Year:             item.Year,
		Semester:         toPgInt2(item.Semester),
		Description:      item.Description,
		ShelfLocation:    toPgText(item.ShelfLocation),
		FilePath:         toPgText(filePath),
		OriginalFilename: toPgText(item.OriginalFilename),
		FileMime:         toPgText(item.FileMime),
		FileSize:         toPgInt8(item.FileSize),
		CreatedBy:        item.CreatedBy,
	})
	if err != nil {
		return domain.LibraryItem{}, mapDBError("create_library_item", err)
	}

	return r.GetLibraryItemByID(ctx, row.ID)
}

// UpdateLibraryItem updates an existing library item and returns the updated record.
func (r *CatalogRepository) UpdateLibraryItem(ctx context.Context, item domain.LibraryItem) (domain.LibraryItem, error) {
	var filePath *string
	if item.FilePath != "" {
		filePath = &item.FilePath
	}

	_, err := r.q.UpdateLibraryItem(ctx, db.UpdateLibraryItemParams{
		ID:               item.ID,
		ItemType:         db.LibraryItemType(item.ItemType),
		Title:            item.Title,
		AuthorName:       item.AuthorName,
		Publisher:        toPgText(item.Publisher),
		Isbn:             toPgText(item.ISBN),
		ProdiID:          item.ProdiID,
		CourseID:         toPgUUID(item.CourseID),
		Year:             item.Year,
		Semester:         toPgInt2(item.Semester),
		Description:      item.Description,
		ShelfLocation:    toPgText(item.ShelfLocation),
		FilePath:         toPgText(filePath),
		OriginalFilename: toPgText(item.OriginalFilename),
		FileMime:         toPgText(item.FileMime),
		FileSize:         toPgInt8(item.FileSize),
	})
	if err != nil {
		return domain.LibraryItem{}, mapDBError("update_library_item", err)
	}

	return r.GetLibraryItemByID(ctx, item.ID)
}

// DeleteLibraryItem deletes a library item by ID.
func (r *CatalogRepository) DeleteLibraryItem(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteLibraryItem(ctx, id)
	if err != nil {
		return mapDBError("delete_library_item", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete_library_item: %w", domain.ErrNotFound)
	}
	return nil
}

// IncrementLibraryViewCount atomically increments view_count for a library item.
func (r *CatalogRepository) IncrementLibraryViewCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementLibraryViewCount(ctx, id); err != nil {
		return mapDBError("increment_library_view_count", err)
	}
	return nil
}

// IncrementLibraryDownloadCount atomically increments download_count for a library item.
func (r *CatalogRepository) IncrementLibraryDownloadCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementLibraryDownloadCount(ctx, id); err != nil {
		return mapDBError("increment_library_download_count", err)
	}
	return nil
}

// --- Journals ---

// ListJournals returns paginated journals matching filter and total count.
func (r *CatalogRepository) ListJournals(ctx context.Context, filter domain.JournalFilter) ([]domain.Journal, int64, error) {
	var journalType db.NullJournalType
	if filter.JournalType != nil {
		journalType = db.NullJournalType{
			JournalType: db.JournalType(*filter.JournalType),
			Valid:       true,
		}
	}

	prodiID := toPgUUID(filter.ProdiID)
	year := toPgInt2(filter.Year)
	q := toPgTextNonEmpty(filter.Query)

	total, err := r.q.CountJournals(ctx, db.CountJournalsParams{
		JournalType: journalType,
		ProdiID:     prodiID,
		Year:        year,
		Q:           q,
	})
	if err != nil {
		return nil, 0, mapDBError("count_journals", err)
	}

	limit, offset := paginationOffsetLimit(filter.Page, filter.PerPage)
	rows, err := r.q.ListJournals(ctx, db.ListJournalsParams{
		Limit:       limit,
		Offset:      offset,
		JournalType: journalType,
		ProdiID:     prodiID,
		Year:        year,
		Q:           q,
		Sort:        filter.Sort,
	})
	if err != nil {
		return nil, 0, mapDBError("list_journals", err)
	}

	items := make([]domain.Journal, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Journal{
			ID:               row.ID,
			JournalType:      domain.JournalType(row.JournalType),
			Title:            row.Title,
			Authors:          row.Authors,
			PublisherJournal: fromPgText(row.PublisherJournal),
			ProdiID:          row.ProdiID,
			ProdiCode:        row.ProdiCode,
			ProdiName:        row.ProdiName,
			Year:             row.Year,
			VolumeIssue:      fromPgText(row.VolumeIssue),
			DOI:              fromPgText(row.Doi),
			ExternalURL:      fromPgText(row.ExternalUrl),
			Abstract:         row.Abstract,
			Keywords:         row.Keywords,
			HasFile:          row.HasFile,
			FilePath:         fromPgTextVal(row.FilePath),
			OriginalFilename: fromPgText(row.OriginalFilename),
			FileMime:         fromPgText(row.FileMime),
			FileSize:         fromPgInt8(row.FileSize),
			ViewCount:        row.ViewCount,
			DownloadCount:    row.DownloadCount,
			CreatedBy:        row.CreatedBy,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, total, nil
}

// GetJournalByID returns a single journal by ID.
func (r *CatalogRepository) GetJournalByID(ctx context.Context, id uuid.UUID) (domain.Journal, error) {
	row, err := r.q.GetJournalByID(ctx, id)
	if err != nil {
		return domain.Journal{}, mapDBError("get_journal_by_id", err)
	}

	return domain.Journal{
		ID:               row.ID,
		JournalType:      domain.JournalType(row.JournalType),
		Title:            row.Title,
		Authors:          row.Authors,
		PublisherJournal: fromPgText(row.PublisherJournal),
		ProdiID:          row.ProdiID,
		ProdiCode:        row.ProdiCode,
		ProdiName:        row.ProdiName,
		Year:             row.Year,
		VolumeIssue:      fromPgText(row.VolumeIssue),
		DOI:              fromPgText(row.Doi),
		ExternalURL:      fromPgText(row.ExternalUrl),
		Abstract:         row.Abstract,
		Keywords:         row.Keywords,
		HasFile:          row.HasFile,
		FilePath:         fromPgTextVal(row.FilePath),
		OriginalFilename: fromPgText(row.OriginalFilename),
		FileMime:         fromPgText(row.FileMime),
		FileSize:         fromPgInt8(row.FileSize),
		ViewCount:        row.ViewCount,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// CreateJournal inserts a new journal and returns the created record.
func (r *CatalogRepository) CreateJournal(ctx context.Context, item domain.Journal) (domain.Journal, error) {
	var filePath *string
	if item.FilePath != "" {
		filePath = &item.FilePath
	}

	row, err := r.q.CreateJournal(ctx, db.CreateJournalParams{
		JournalType:      db.JournalType(item.JournalType),
		Title:            item.Title,
		Authors:          item.Authors,
		PublisherJournal: toPgText(item.PublisherJournal),
		ProdiID:          item.ProdiID,
		Year:             item.Year,
		VolumeIssue:      toPgText(item.VolumeIssue),
		Doi:              toPgText(item.DOI),
		ExternalUrl:      toPgText(item.ExternalURL),
		Abstract:         item.Abstract,
		Keywords:         item.Keywords,
		FilePath:         toPgText(filePath),
		OriginalFilename: toPgText(item.OriginalFilename),
		FileMime:         toPgText(item.FileMime),
		FileSize:         toPgInt8(item.FileSize),
		CreatedBy:        item.CreatedBy,
	})
	if err != nil {
		return domain.Journal{}, mapDBError("create_journal", err)
	}

	return r.GetJournalByID(ctx, row.ID)
}

// UpdateJournal updates an existing journal and returns the updated record.
func (r *CatalogRepository) UpdateJournal(ctx context.Context, item domain.Journal) (domain.Journal, error) {
	var filePath *string
	if item.FilePath != "" {
		filePath = &item.FilePath
	}

	_, err := r.q.UpdateJournal(ctx, db.UpdateJournalParams{
		ID:               item.ID,
		JournalType:      db.JournalType(item.JournalType),
		Title:            item.Title,
		Authors:          item.Authors,
		PublisherJournal: toPgText(item.PublisherJournal),
		ProdiID:          item.ProdiID,
		Year:             item.Year,
		VolumeIssue:      toPgText(item.VolumeIssue),
		Doi:              toPgText(item.DOI),
		ExternalUrl:      toPgText(item.ExternalURL),
		Abstract:         item.Abstract,
		Keywords:         item.Keywords,
		FilePath:         toPgText(filePath),
		OriginalFilename: toPgText(item.OriginalFilename),
		FileMime:         toPgText(item.FileMime),
		FileSize:         toPgInt8(item.FileSize),
	})
	if err != nil {
		return domain.Journal{}, mapDBError("update_journal", err)
	}

	return r.GetJournalByID(ctx, item.ID)
}

// DeleteJournal deletes a journal by ID.
func (r *CatalogRepository) DeleteJournal(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteJournal(ctx, id)
	if err != nil {
		return mapDBError("delete_journal", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete_journal: %w", domain.ErrNotFound)
	}
	return nil
}

// IncrementJournalViewCount atomically increments view_count for a journal.
func (r *CatalogRepository) IncrementJournalViewCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementJournalViewCount(ctx, id); err != nil {
		return mapDBError("increment_journal_view_count", err)
	}
	return nil
}

// IncrementJournalDownloadCount atomically increments download_count for a journal.
func (r *CatalogRepository) IncrementJournalDownloadCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementJournalDownloadCount(ctx, id); err != nil {
		return mapDBError("increment_journal_download_count", err)
	}
	return nil
}

// --- Theses ---

// ListTheses returns paginated theses matching filter and total count.
func (r *CatalogRepository) ListTheses(ctx context.Context, filter domain.ThesisFilter) ([]domain.Thesis, int64, error) {
	prodiID := toPgUUID(filter.ProdiID)
	gradYear := toPgInt2(filter.GraduationYear)
	q := toPgTextNonEmpty(filter.Query)

	total, err := r.q.CountTheses(ctx, db.CountThesesParams{
		ProdiID:        prodiID,
		GraduationYear: gradYear,
		Q:              q,
	})
	if err != nil {
		return nil, 0, mapDBError("count_theses", err)
	}

	limit, offset := paginationOffsetLimit(filter.Page, filter.PerPage)
	rows, err := r.q.ListTheses(ctx, db.ListThesesParams{
		Limit:          limit,
		Offset:         offset,
		ProdiID:        prodiID,
		GraduationYear: gradYear,
		Q:              q,
		Sort:           filter.Sort,
	})
	if err != nil {
		return nil, 0, mapDBError("list_theses", err)
	}

	items := make([]domain.Thesis, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Thesis{
			ID:               row.ID,
			Title:            row.Title,
			AuthorName:       row.AuthorName,
			NIM:              row.Nim,
			ProdiID:          row.ProdiID,
			ProdiCode:        row.ProdiCode,
			ProdiName:        row.ProdiName,
			GraduationYear:   row.GraduationYear,
			Supervisor1:      row.Supervisor1,
			Supervisor2:      fromPgText(row.Supervisor2),
			Abstract:         row.Abstract,
			Keywords:         row.Keywords,
			IsDownloadable:   row.IsDownloadable,
			HasFile:          row.HasFile,
			FilePath:         row.FilePath,
			OriginalFilename: row.OriginalFilename,
			FileMime:         row.FileMime,
			FileSize:         row.FileSize,
			ViewCount:        row.ViewCount,
			DownloadCount:    row.DownloadCount,
			CreatedBy:        row.CreatedBy,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, total, nil
}

// GetThesisByID returns a single thesis by ID.
func (r *CatalogRepository) GetThesisByID(ctx context.Context, id uuid.UUID) (domain.Thesis, error) {
	row, err := r.q.GetThesisByID(ctx, id)
	if err != nil {
		return domain.Thesis{}, mapDBError("get_thesis_by_id", err)
	}

	return domain.Thesis{
		ID:               row.ID,
		Title:            row.Title,
		AuthorName:       row.AuthorName,
		NIM:              row.Nim,
		ProdiID:          row.ProdiID,
		ProdiCode:        row.ProdiCode,
		ProdiName:        row.ProdiName,
		GraduationYear:   row.GraduationYear,
		Supervisor1:      row.Supervisor1,
		Supervisor2:      fromPgText(row.Supervisor2),
		Abstract:         row.Abstract,
		Keywords:         row.Keywords,
		IsDownloadable:   row.IsDownloadable,
		HasFile:          row.HasFile,
		FilePath:         row.FilePath,
		OriginalFilename: row.OriginalFilename,
		FileMime:         row.FileMime,
		FileSize:         row.FileSize,
		ViewCount:        row.ViewCount,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// CreateThesis inserts a new thesis and returns the created record.
func (r *CatalogRepository) CreateThesis(ctx context.Context, item domain.Thesis) (domain.Thesis, error) {
	row, err := r.q.CreateThesis(ctx, db.CreateThesisParams{
		Title:            item.Title,
		AuthorName:       item.AuthorName,
		Nim:              item.NIM,
		ProdiID:          item.ProdiID,
		GraduationYear:   item.GraduationYear,
		Supervisor1:      item.Supervisor1,
		Supervisor2:      toPgText(item.Supervisor2),
		Abstract:         item.Abstract,
		Keywords:         item.Keywords,
		IsDownloadable:   item.IsDownloadable,
		FilePath:         item.FilePath,
		OriginalFilename: item.OriginalFilename,
		FileMime:         item.FileMime,
		FileSize:         item.FileSize,
		CreatedBy:        item.CreatedBy,
	})
	if err != nil {
		return domain.Thesis{}, mapDBError("create_thesis", err)
	}

	return r.GetThesisByID(ctx, row.ID)
}

// UpdateThesis updates an existing thesis and returns the updated record.
func (r *CatalogRepository) UpdateThesis(ctx context.Context, item domain.Thesis) (domain.Thesis, error) {
	_, err := r.q.UpdateThesis(ctx, db.UpdateThesisParams{
		ID:               item.ID,
		Title:            item.Title,
		AuthorName:       item.AuthorName,
		Nim:              item.NIM,
		ProdiID:          item.ProdiID,
		GraduationYear:   item.GraduationYear,
		Supervisor1:      item.Supervisor1,
		Supervisor2:      toPgText(item.Supervisor2),
		Abstract:         item.Abstract,
		Keywords:         item.Keywords,
		IsDownloadable:   item.IsDownloadable,
		FilePath:         item.FilePath,
		OriginalFilename: item.OriginalFilename,
		FileMime:         item.FileMime,
		FileSize:         item.FileSize,
	})
	if err != nil {
		return domain.Thesis{}, mapDBError("update_thesis", err)
	}

	return r.GetThesisByID(ctx, item.ID)
}

// DeleteThesis deletes a thesis by ID.
func (r *CatalogRepository) DeleteThesis(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteThesis(ctx, id)
	if err != nil {
		return mapDBError("delete_thesis", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete_thesis: %w", domain.ErrNotFound)
	}
	return nil
}

// IncrementThesisViewCount atomically increments view_count for a thesis.
func (r *CatalogRepository) IncrementThesisViewCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementThesisViewCount(ctx, id); err != nil {
		return mapDBError("increment_thesis_view_count", err)
	}
	return nil
}

// IncrementThesisDownloadCount atomically increments download_count for a thesis.
func (r *CatalogRepository) IncrementThesisDownloadCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementThesisDownloadCount(ctx, id); err != nil {
		return mapDBError("increment_thesis_download_count", err)
	}
	return nil
}

// --- Downloads ---

// ListDownloads returns paginated download items matching filter and total count.
func (r *CatalogRepository) ListDownloads(ctx context.Context, filter domain.DownloadFilter) ([]domain.DownloadItem, int64, error) {
	var cat db.NullDownloadCategory
	if filter.Category != nil {
		cat = db.NullDownloadCategory{
			DownloadCategory: db.DownloadCategory(*filter.Category),
			Valid:            true,
		}
	}
	q := toPgTextNonEmpty(filter.Query)

	total, err := r.q.CountDownloads(ctx, db.CountDownloadsParams{
		Category: cat,
		Q:        q,
	})
	if err != nil {
		return nil, 0, mapDBError("count_downloads", err)
	}

	limit, offset := paginationOffsetLimit(filter.Page, filter.PerPage)
	rows, err := r.q.ListDownloads(ctx, db.ListDownloadsParams{
		Limit:    limit,
		Offset:   offset,
		Category: cat,
		Q:        q,
		Sort:     filter.Sort,
	})
	if err != nil {
		return nil, 0, mapDBError("list_downloads", err)
	}

	items := make([]domain.DownloadItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.DownloadItem{
			ID:               row.ID,
			Category:         domain.DownloadCategory(row.Category),
			Title:            row.Title,
			Description:      row.Description,
			VersionLabel:     fromPgText(row.VersionLabel),
			HasFile:          row.HasFile,
			FilePath:         row.FilePath,
			OriginalFilename: row.OriginalFilename,
			FileMime:         row.FileMime,
			FileSize:         row.FileSize,
			DownloadCount:    row.DownloadCount,
			CreatedBy:        row.CreatedBy,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, total, nil
}

// GetDownloadByID returns a single download item by ID.
func (r *CatalogRepository) GetDownloadByID(ctx context.Context, id uuid.UUID) (domain.DownloadItem, error) {
	row, err := r.q.GetDownloadByID(ctx, id)
	if err != nil {
		return domain.DownloadItem{}, mapDBError("get_download_by_id", err)
	}

	return domain.DownloadItem{
		ID:               row.ID,
		Category:         domain.DownloadCategory(row.Category),
		Title:            row.Title,
		Description:      row.Description,
		VersionLabel:     fromPgText(row.VersionLabel),
		HasFile:          row.HasFile,
		FilePath:         row.FilePath,
		OriginalFilename: row.OriginalFilename,
		FileMime:         row.FileMime,
		FileSize:         row.FileSize,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// CreateDownload inserts a new download item and returns the created record.
func (r *CatalogRepository) CreateDownload(ctx context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	row, err := r.q.CreateDownload(ctx, db.CreateDownloadParams{
		Category:         db.DownloadCategory(item.Category),
		Title:            item.Title,
		Description:      item.Description,
		VersionLabel:     toPgText(item.VersionLabel),
		FilePath:         item.FilePath,
		OriginalFilename: item.OriginalFilename,
		FileMime:         item.FileMime,
		FileSize:         item.FileSize,
		CreatedBy:        item.CreatedBy,
	})
	if err != nil {
		return domain.DownloadItem{}, mapDBError("create_download", err)
	}

	return domain.DownloadItem{
		ID:               row.ID,
		Category:         domain.DownloadCategory(row.Category),
		Title:            row.Title,
		Description:      row.Description,
		VersionLabel:     fromPgText(row.VersionLabel),
		HasFile:          row.HasFile,
		FilePath:         row.FilePath,
		OriginalFilename: row.OriginalFilename,
		FileMime:         row.FileMime,
		FileSize:         row.FileSize,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// UpdateDownload updates an existing download item and returns the updated record.
func (r *CatalogRepository) UpdateDownload(ctx context.Context, item domain.DownloadItem) (domain.DownloadItem, error) {
	row, err := r.q.UpdateDownload(ctx, db.UpdateDownloadParams{
		ID:               item.ID,
		Category:         db.DownloadCategory(item.Category),
		Title:            item.Title,
		Description:      item.Description,
		VersionLabel:     toPgText(item.VersionLabel),
		FilePath:         item.FilePath,
		OriginalFilename: item.OriginalFilename,
		FileMime:         item.FileMime,
		FileSize:         item.FileSize,
	})
	if err != nil {
		return domain.DownloadItem{}, mapDBError("update_download", err)
	}

	return domain.DownloadItem{
		ID:               row.ID,
		Category:         domain.DownloadCategory(row.Category),
		Title:            row.Title,
		Description:      row.Description,
		VersionLabel:     fromPgText(row.VersionLabel),
		HasFile:          row.HasFile,
		FilePath:         row.FilePath,
		OriginalFilename: row.OriginalFilename,
		FileMime:         row.FileMime,
		FileSize:         row.FileSize,
		DownloadCount:    row.DownloadCount,
		CreatedBy:        row.CreatedBy,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

// DeleteDownload deletes a download item by ID.
func (r *CatalogRepository) DeleteDownload(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q.DeleteDownload(ctx, id)
	if err != nil {
		return mapDBError("delete_download", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete_download: %w", domain.ErrNotFound)
	}
	return nil
}

// IncrementDownloadCount atomically increments download_count for a download item.
func (r *CatalogRepository) IncrementDownloadCount(ctx context.Context, id uuid.UUID) error {
	if err := r.q.IncrementDownloadCount(ctx, id); err != nil {
		return mapDBError("increment_download_count", err)
	}
	return nil
}

// --- Bookmarks ---

// ListBookmarksByUser returns bookmarks belonging to a user, optionally filtered by item type.
func (r *CatalogRepository) ListBookmarksByUser(ctx context.Context, userID uuid.UUID, itemType *domain.CatalogResourceType) ([]domain.Bookmark, error) {
	var rt db.NullCatalogResourceType
	if itemType != nil {
		rt = db.NullCatalogResourceType{
			CatalogResourceType: db.CatalogResourceType(*itemType),
			Valid:               true,
		}
	}

	rows, err := r.q.ListBookmarksByUser(ctx, db.ListBookmarksByUserParams{
		UserID:   userID,
		ItemType: rt,
	})
	if err != nil {
		return nil, mapDBError("list_bookmarks_by_user", err)
	}

	items := make([]domain.Bookmark, 0, len(rows))
	for _, row := range rows {
		var year *int16
		if row.Year != 0 {
			y := row.Year
			year = &y
		}
		var prodiName *string
		if row.ProdiName != "" {
			pn := row.ProdiName
			prodiName = &pn
		}

		items = append(items, domain.Bookmark{
			ID:        row.ID,
			UserID:    row.UserID,
			ItemType:  domain.CatalogResourceType(row.ItemType),
			ItemID:    row.ItemID,
			Title:     row.Title,
			Author:    row.Author,
			Year:      year,
			ProdiName: prodiName,
			CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

// CreateBookmark inserts a new bookmark for a user.
func (r *CatalogRepository) CreateBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) (domain.Bookmark, error) {
	row, err := r.q.CreateBookmark(ctx, db.CreateBookmarkParams{
		UserID:   userID,
		ItemType: db.CatalogResourceType(itemType),
		ItemID:   itemID,
	})
	if err != nil {
		return domain.Bookmark{}, mapDBError("create_bookmark", err)
	}

	return domain.Bookmark{
		ID:        row.ID,
		UserID:    row.UserID,
		ItemType:  domain.CatalogResourceType(row.ItemType),
		ItemID:    row.ItemID,
		CreatedAt: row.CreatedAt,
	}, nil
}

// DeleteBookmark removes a bookmark owned by userID.
func (r *CatalogRepository) DeleteBookmark(ctx context.Context, userID uuid.UUID, itemType domain.CatalogResourceType, itemID uuid.UUID) error {
	affected, err := r.q.DeleteBookmark(ctx, db.DeleteBookmarkParams{
		UserID:   userID,
		ItemType: db.CatalogResourceType(itemType),
		ItemID:   itemID,
	})
	if err != nil {
		return mapDBError("delete_bookmark", err)
	}
	if affected == 0 {
		return fmt.Errorf("delete_bookmark: %w", domain.ErrNotFound)
	}
	return nil
}

// CheckCatalogResourceExists checks whether the referenced catalog item exists.
func (r *CatalogRepository) CheckCatalogResourceExists(ctx context.Context, itemType domain.CatalogResourceType, itemID uuid.UUID) (bool, error) {
	switch itemType {
	case domain.ResourceLibrary:
		ok, err := r.q.CheckLibraryExists(ctx, itemID)
		return ok, mapDBError("check_library_exists", err)
	case domain.ResourceJournal:
		ok, err := r.q.CheckJournalExists(ctx, itemID)
		return ok, mapDBError("check_journal_exists", err)
	case domain.ResourceThesis:
		ok, err := r.q.CheckThesisExists(ctx, itemID)
		return ok, mapDBError("check_thesis_exists", err)
	case domain.ResourceDownload:
		ok, err := r.q.CheckDownloadExists(ctx, itemID)
		return ok, mapDBError("check_download_exists", err)
	default:
		return false, domain.ErrValidation
	}
}

// --- Home & Search ---

// GetHomeStats returns aggregate catalog counts for the home page.
func (r *CatalogRepository) GetHomeStats(ctx context.Context) (domain.HomeStats, error) {
	row, err := r.q.GetHomeStats(ctx)
	if err != nil {
		return domain.HomeStats{}, mapDBError("get_home_stats", err)
	}
	return domain.HomeStats{
		TotalBooks:             row.TotalBooks,
		TotalTeachingMaterials: row.TotalTeachingMaterials,
		TotalJournals:          row.TotalJournals,
		TotalTheses:            row.TotalTheses,
		TotalDownloads:         row.TotalDownloads,
	}, nil
}

// ListRecentCollections returns recent items across library, journals, and theses.
func (r *CatalogRepository) ListRecentCollections(ctx context.Context, limit int32) ([]domain.HomeCollectionItem, error) {
	rows, err := r.q.ListRecentCollections(ctx, limit)
	if err != nil {
		return nil, mapDBError("list_recent_collections", err)
	}

	items := make([]domain.HomeCollectionItem, 0, len(rows))
	for _, row := range rows {
		var prodiName *string
		if row.ProdiName != "" {
			pn := row.ProdiName
			prodiName = &pn
		}
		items = append(items, domain.HomeCollectionItem{
			ID:             row.ID,
			ResourceType:   row.ResourceType,
			Title:          row.Title,
			Author:         row.Author,
			Year:           row.Year,
			ProdiName:      prodiName,
			IsDownloadable: row.IsDownloadable,
			CreatedAt:      row.CreatedAt,
		})
	}
	return items, nil
}

// GlobalSearch runs full-text search across all catalog tables.
func (r *CatalogRepository) GlobalSearch(ctx context.Context, filter domain.SearchFilter) ([]domain.SearchResult, int64, error) {
	resourceType := toPgTextNonEmpty(filter.Type)
	prodiID := toPgUUID(filter.ProdiID)
	year := toPgInt2(filter.Year)
	q := toPgTextNonEmpty(filter.Query)

	total, err := r.q.CountGlobalSearch(ctx, db.CountGlobalSearchParams{
		ResourceType: resourceType,
		ProdiID:      prodiID,
		Year:         year,
		Q:            q,
	})
	if err != nil {
		return nil, 0, mapDBError("count_global_search", err)
	}

	limit, offset := paginationOffsetLimit(filter.Page, filter.PerPage)
	rows, err := r.q.GlobalSearch(ctx, db.GlobalSearchParams{
		Limit:        limit,
		Offset:       offset,
		ResourceType: resourceType,
		ProdiID:      prodiID,
		Year:         year,
		Q:            q,
		Sort:         filter.Sort,
	})
	if err != nil {
		return nil, 0, mapDBError("global_search", err)
	}

	items := make([]domain.SearchResult, 0, len(rows))
	for _, row := range rows {
		var prodiName *string
		if row.ProdiName != "" {
			pn := row.ProdiName
			prodiName = &pn
		}
		items = append(items, domain.SearchResult{
			ID:             row.ID,
			ResourceType:   row.ResourceType,
			Title:          row.Title,
			Author:         row.Author,
			Year:           row.Year,
			ProdiName:      prodiName,
			Snippet:        row.Snippet,
			IsDownloadable: row.IsDownloadable,
			ViewCount:      row.ViewCount,
			DownloadCount:  row.DownloadCount,
			CreatedAt:      row.CreatedAt,
		})
	}
	return items, total, nil
}
