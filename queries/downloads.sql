-- name: ListDownloads :many
SELECT
    id, category, title, description, version_label,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    download_count, created_by, created_at, updated_at
FROM downloads
WHERE (sqlc.narg('category')::download_category IS NULL OR category = sqlc.narg('category')::download_category)
  AND (
      sqlc.narg('q')::text IS NULL
      OR search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'popular_downloads' THEN download_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'oldest' THEN created_at END ASC NULLS LAST,
    created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountDownloads :one
SELECT COUNT(*)
FROM downloads
WHERE (sqlc.narg('category')::download_category IS NULL OR category = sqlc.narg('category')::download_category)
  AND (
      sqlc.narg('q')::text IS NULL
      OR search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
      OR title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
  );

-- name: GetDownloadByID :one
SELECT
    id, category, title, description, version_label,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    download_count, created_by, created_at, updated_at
FROM downloads
WHERE id = $1
LIMIT 1;

-- name: CreateDownload :one
INSERT INTO downloads (
    category, title, description, version_label,
    file_path, original_filename, file_mime, file_size, created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, category, title, description, version_label,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    download_count, created_by, created_at, updated_at;

-- name: UpdateDownload :one
UPDATE downloads
SET category = $2,
    title = $3,
    description = $4,
    version_label = $5,
    file_path = $6,
    original_filename = $7,
    file_mime = $8,
    file_size = $9,
    updated_at = NOW()
WHERE id = $1
RETURNING id, category, title, description, version_label,
    (file_path IS NOT NULL)::boolean AS has_file,
    file_path, original_filename, file_mime, file_size,
    download_count, created_by, created_at, updated_at;

-- name: DeleteDownload :execrows
DELETE FROM downloads
WHERE id = $1;

-- name: IncrementDownloadCount :exec
UPDATE downloads
SET download_count = download_count + 1
WHERE id = $1;
