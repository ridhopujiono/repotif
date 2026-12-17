-- name: ListBookmarksByUser :many
SELECT
    b.id,
    b.user_id,
    b.item_type,
    b.item_id,
    b.created_at,
    COALESCE(li.title, j.title, t.title, d.title, '')::text AS title,
    COALESCE(li.author_name, j.authors, t.author_name, '')::text AS author,
    COALESCE(li.year, j.year, t.graduation_year)::smallint AS year,
    COALESCE(lp.name, jp.name, tp.name)::text AS prodi_name
FROM bookmarks b
LEFT JOIN library_items li ON b.item_type = 'library' AND li.id = b.item_id
LEFT JOIN prodi lp ON lp.id = li.prodi_id
LEFT JOIN journals j ON b.item_type = 'journal' AND j.id = b.item_id
LEFT JOIN prodi jp ON jp.id = j.prodi_id
LEFT JOIN theses t ON b.item_type = 'thesis' AND t.id = b.item_id
LEFT JOIN prodi tp ON tp.id = t.prodi_id
LEFT JOIN downloads d ON b.item_type = 'download' AND d.id = b.item_id
WHERE b.user_id = $1
  AND (sqlc.narg('item_type')::catalog_resource_type IS NULL OR b.item_type = sqlc.narg('item_type')::catalog_resource_type)
ORDER BY b.created_at DESC;

-- name: CreateBookmark :one
INSERT INTO bookmarks (user_id, item_type, item_id)
VALUES ($1, $2, $3)
RETURNING id, user_id, item_type, item_id, created_at;

-- name: DeleteBookmark :execrows
DELETE FROM bookmarks
WHERE user_id = $1 AND item_type = $2 AND item_id = $3;

-- name: CheckLibraryExists :one
SELECT EXISTS(SELECT 1 FROM library_items WHERE id = $1);

-- name: CheckJournalExists :one
SELECT EXISTS(SELECT 1 FROM journals WHERE id = $1);

-- name: CheckThesisExists :one
SELECT EXISTS(SELECT 1 FROM theses WHERE id = $1);

-- name: CheckDownloadExists :one
SELECT EXISTS(SELECT 1 FROM downloads WHERE id = $1);
