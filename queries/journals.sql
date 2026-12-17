-- name: ListJournals :many
SELECT
    j.id, j.journal_type, j.title, j.authors, j.publisher_journal,
    j.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    j.year, j.volume_issue, j.doi, j.external_url, j.abstract, j.keywords,
    (j.file_path IS NOT NULL)::boolean AS has_file,
    j.file_path, j.original_filename, j.file_mime, j.file_size,
    j.view_count, j.download_count, j.created_by, j.created_at, j.updated_at
FROM journals j
JOIN prodi p ON p.id = j.prodi_id
WHERE (sqlc.narg('journal_type')::journal_type IS NULL OR j.journal_type = sqlc.narg('journal_type')::journal_type)
  AND (sqlc.narg('prodi_id')::uuid IS NULL OR j.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('year')::smallint IS NULL OR j.year = sqlc.narg('year')::smallint)
  AND (
      sqlc.narg('q')::text IS NULL
      OR j.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR j.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR j.authors ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR coalesce(j.doi, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'relevance' AND sqlc.narg('q')::text IS NOT NULL
        THEN ts_rank(j.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_views' THEN j.view_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_downloads' THEN j.download_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'oldest' THEN j.created_at END ASC NULLS LAST,
    j.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountJournals :one
SELECT COUNT(*)
FROM journals j
WHERE (sqlc.narg('journal_type')::journal_type IS NULL OR j.journal_type = sqlc.narg('journal_type')::journal_type)
  AND (sqlc.narg('prodi_id')::uuid IS NULL OR j.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('year')::smallint IS NULL OR j.year = sqlc.narg('year')::smallint)
  AND (
      sqlc.narg('q')::text IS NULL
      OR j.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR j.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR j.authors ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR coalesce(j.doi, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  );

-- name: GetJournalByID :one
SELECT
    j.id, j.journal_type, j.title, j.authors, j.publisher_journal,
    j.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    j.year, j.volume_issue, j.doi, j.external_url, j.abstract, j.keywords,
    (j.file_path IS NOT NULL)::boolean AS has_file,
    j.file_path, j.original_filename, j.file_mime, j.file_size,
    j.view_count, j.download_count, j.created_by, j.created_at, j.updated_at
FROM journals j
JOIN prodi p ON p.id = j.prodi_id
WHERE j.id = $1
LIMIT 1;

-- name: CreateJournal :one
INSERT INTO journals (
    journal_type, title, authors, publisher_journal, prodi_id, year, volume_issue,
    doi, external_url, abstract, keywords,
    file_path, original_filename, file_mime, file_size, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING id, journal_type, title, authors, publisher_journal, prodi_id, year, volume_issue,
    doi, external_url, abstract, keywords,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: UpdateJournal :one
UPDATE journals
SET journal_type = $2,
    title = $3,
    authors = $4,
    publisher_journal = $5,
    prodi_id = $6,
    year = $7,
    volume_issue = $8,
    doi = $9,
    external_url = $10,
    abstract = $11,
    keywords = $12,
    file_path = $13,
    original_filename = $14,
    file_mime = $15,
    file_size = $16,
    updated_at = NOW()
WHERE id = $1
RETURNING id, journal_type, title, authors, publisher_journal, prodi_id, year, volume_issue,
    doi, external_url, abstract, keywords,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: DeleteJournal :execrows
DELETE FROM journals
WHERE id = $1;

-- name: IncrementJournalViewCount :exec
UPDATE journals
SET view_count = view_count + 1
WHERE id = $1;

-- name: IncrementJournalDownloadCount :exec
UPDATE journals
SET download_count = download_count + 1
WHERE id = $1;
