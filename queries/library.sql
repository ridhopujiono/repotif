-- name: ListLibraryItems :many
SELECT
    li.id, li.item_type, li.title, li.author_name, li.publisher, li.isbn,
    li.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    li.course_id, c.code AS course_code, c.name AS course_name,
    li.year, li.semester, li.description, li.shelf_location,
    (li.file_path IS NOT NULL)::boolean AS has_file,
    li.file_path, li.original_filename, li.file_mime, li.file_size,
    li.view_count, li.download_count, li.created_by, li.created_at, li.updated_at
FROM library_items li
JOIN prodi p ON p.id = li.prodi_id
LEFT JOIN courses c ON c.id = li.course_id
WHERE (sqlc.narg('item_type')::library_item_type IS NULL OR li.item_type = sqlc.narg('item_type')::library_item_type)
  AND (sqlc.narg('prodi_id')::uuid IS NULL OR li.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('course_id')::uuid IS NULL OR li.course_id = sqlc.narg('course_id')::uuid)
  AND (sqlc.narg('year')::smallint IS NULL OR li.year = sqlc.narg('year')::smallint)
  AND (
      sqlc.narg('has_ebook')::boolean IS NULL
      OR (sqlc.narg('has_ebook')::boolean = TRUE AND li.file_path IS NOT NULL)
      OR (sqlc.narg('has_ebook')::boolean = FALSE AND li.file_path IS NULL)
  )
  AND (
      sqlc.narg('q')::text IS NULL
      OR li.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR li.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR li.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR coalesce(li.isbn, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'relevance' AND sqlc.narg('q')::text IS NOT NULL
        THEN ts_rank(li.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_views' THEN li.view_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_downloads' THEN li.download_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'oldest' THEN li.created_at END ASC NULLS LAST,
    li.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountLibraryItems :one
SELECT COUNT(*)
FROM library_items li
WHERE (sqlc.narg('item_type')::library_item_type IS NULL OR li.item_type = sqlc.narg('item_type')::library_item_type)
  AND (sqlc.narg('prodi_id')::uuid IS NULL OR li.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('course_id')::uuid IS NULL OR li.course_id = sqlc.narg('course_id')::uuid)
  AND (sqlc.narg('year')::smallint IS NULL OR li.year = sqlc.narg('year')::smallint)
  AND (
      sqlc.narg('has_ebook')::boolean IS NULL
      OR (sqlc.narg('has_ebook')::boolean = TRUE AND li.file_path IS NOT NULL)
      OR (sqlc.narg('has_ebook')::boolean = FALSE AND li.file_path IS NULL)
  )
  AND (
      sqlc.narg('q')::text IS NULL
      OR li.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR li.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR li.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      OR coalesce(li.isbn, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  );

-- name: GetLibraryItemByID :one
SELECT
    li.id, li.item_type, li.title, li.author_name, li.publisher, li.isbn,
    li.prodi_id, p.code AS prodi_code, p.name AS prodi_name,
    li.course_id, c.code AS course_code, c.name AS course_name,
    li.year, li.semester, li.description, li.shelf_location,
    (li.file_path IS NOT NULL)::boolean AS has_file,
    li.file_path, li.original_filename, li.file_mime, li.file_size,
    li.view_count, li.download_count, li.created_by, li.created_at, li.updated_at
FROM library_items li
JOIN prodi p ON p.id = li.prodi_id
LEFT JOIN courses c ON c.id = li.course_id
WHERE li.id = $1
LIMIT 1;

-- name: CreateLibraryItem :one
INSERT INTO library_items (
    item_type, title, author_name, publisher, isbn, prodi_id, course_id,
    year, semester, description, shelf_location,
    file_path, original_filename, file_mime, file_size, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING id, item_type, title, author_name, publisher, isbn, prodi_id, course_id,
    year, semester, description, shelf_location,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: UpdateLibraryItem :one
UPDATE library_items
SET item_type = $2,
    title = $3,
    author_name = $4,
    publisher = $5,
    isbn = $6,
    prodi_id = $7,
    course_id = $8,
    year = $9,
    semester = $10,
    description = $11,
    shelf_location = $12,
    file_path = $13,
    original_filename = $14,
    file_mime = $15,
    file_size = $16,
    updated_at = NOW()
WHERE id = $1
RETURNING id, item_type, title, author_name, publisher, isbn, prodi_id, course_id,
    year, semester, description, shelf_location,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    view_count, download_count, created_by, created_at, updated_at;

-- name: DeleteLibraryItem :execrows
DELETE FROM library_items
WHERE id = $1;

-- name: IncrementLibraryViewCount :exec
UPDATE library_items
SET view_count = view_count + 1
WHERE id = $1;

-- name: IncrementLibraryDownloadCount :exec
UPDATE library_items
SET download_count = download_count + 1
WHERE id = $1;
