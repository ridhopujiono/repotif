-- name: ListTheses :many
SELECT
    t.id, t.title, t.author_name, t.nim,
    t.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    t.graduation_year, t.supervisor_1, t.supervisor_2,
    t.abstract, t.keywords, t.is_downloadable,
    (t.file_path IS NOT NULL)::boolean AS has_file,
    t.file_path, t.original_filename, t.file_mime, t.file_size,
    t.view_count, t.download_count, t.created_by, t.created_at, t.updated_at
FROM theses t
JOIN prodi p ON p.id = t.prodi_id
WHERE (sqlc.narg('prodi_id')::uuid IS NULL OR t.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('graduation_year')::smallint IS NULL OR t.graduation_year = sqlc.narg('graduation_year')::smallint)
  AND (
      sqlc.narg('q')::text IS NULL
      OR t.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR t.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR t.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR t.nim ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'relevance' AND sqlc.narg('q')::text IS NOT NULL
        THEN ts_rank(t.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_views' THEN t.view_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_downloads' THEN t.download_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'oldest' THEN t.created_at END ASC NULLS LAST,
    t.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountTheses :one
SELECT COUNT(*)
FROM theses t
WHERE (sqlc.narg('prodi_id')::uuid IS NULL OR t.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('graduation_year')::smallint IS NULL OR t.graduation_year = sqlc.narg('graduation_year')::smallint)
  AND (
      sqlc.narg('q')::text IS NULL
      OR t.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR t.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR t.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR t.nim ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  );

-- name: GetThesisByID :one
SELECT
    t.id, t.title, t.author_name, t.nim,
    t.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    t.graduation_year, t.supervisor_1, t.supervisor_2,
    t.abstract, t.keywords, t.is_downloadable,
    (t.file_path IS NOT NULL)::boolean AS has_file,
    t.file_path, t.original_filename, t.file_mime, t.file_size,
    t.view_count, t.download_count, t.created_by, t.created_at, t.updated_at
FROM theses t
JOIN prodi p ON p.id = t.prodi_id
WHERE t.id = $1
LIMIT 1;

-- name: CreateThesis :one
INSERT INTO theses (
    title, author_name, nim, prodi_id, graduation_year, supervisor_1, supervisor_2,
    abstract, keywords, is_downloadable,
    file_path, original_filename, file_mime, file_size, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING id, title, author_name, nim, prodi_id, graduation_year, supervisor_1, supervisor_2,
    abstract, keywords, is_downloadable,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: UpdateThesis :one
UPDATE theses
SET title = $2,
    author_name = $3,
    nim = $4,
    prodi_id = $5,
    graduation_year = $6,
    supervisor_1 = $7,
    supervisor_2 = $8,
    abstract = $9,
    keywords = $10,
    is_downloadable = $11,
    file_path = $12,
    original_filename = $13,
    file_mime = $14,
    file_size = $15,
    updated_at = NOW()
WHERE id = $1
RETURNING id, title, author_name, nim, prodi_id, graduation_year, supervisor_1, supervisor_2,
    abstract, keywords, is_downloadable,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: DeleteThesis :execrows
DELETE FROM theses
WHERE id = $1;

-- name: IncrementThesisViewCount :exec
UPDATE theses
SET view_count = view_count + 1
WHERE id = $1;

-- name: IncrementThesisDownloadCount :exec
UPDATE theses
SET download_count = download_count + 1
WHERE id = $1;
