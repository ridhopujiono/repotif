-- name: GetHomeStats :one
SELECT
    (SELECT COUNT(*) FROM library_items WHERE item_type = 'book') AS total_books,
    (SELECT COUNT(*) FROM library_items WHERE item_type = 'teaching_material') AS total_teaching_materials,
    (SELECT COUNT(*) FROM journals) AS total_journals,
    (SELECT COUNT(*) FROM theses) AS total_theses,
    (SELECT COUNT(*) FROM downloads) AS total_downloads;

-- name: ListRecentCollections :many
SELECT id, resource_type, title, author, year, prodi_name, is_downloadable, created_at
FROM (
    SELECT
        li.id,
        li.item_type::text AS resource_type,
        li.title::text AS title,
        li.author_name::text AS author,
        li.year,
        p.name::text AS prodi_name,
        TRUE AS is_downloadable,
        li.created_at
    FROM library_items li
    JOIN prodi p ON p.id = li.prodi_id
    UNION ALL
    SELECT
        j.id,
        'journal'::text AS resource_type,
        j.title::text AS title,
        j.authors::text AS author,
        j.year,
        p.name::text AS prodi_name,
        TRUE AS is_downloadable,
        j.created_at
    FROM journals j
    JOIN prodi p ON p.id = j.prodi_id
    UNION ALL
    SELECT
        t.id,
        'thesis'::text AS resource_type,
        t.title::text AS title,
        t.author_name::text AS author,
        t.graduation_year AS year,
        p.name::text AS prodi_name,
        t.is_downloadable,
        t.created_at
    FROM theses t
    JOIN prodi p ON p.id = t.prodi_id
) combined
ORDER BY created_at DESC
LIMIT $1;

-- name: GlobalSearch :many
WITH combined AS (
    SELECT
        li.id,
        li.item_type::text AS resource_type,
        li.title::text AS title,
        li.author_name::text AS author,
        li.year,
        li.prodi_id,
        p.name::text AS prodi_name,
        left(coalesce(li.description, ''), 180)::text AS snippet,
        TRUE AS is_downloadable,
        li.view_count,
        li.download_count,
        li.created_at,
        CASE WHEN sqlc.narg('q')::text IS NULL THEN 0::real
             ELSE ts_rank(li.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END AS rank
    FROM library_items li
    JOIN prodi p ON p.id = li.prodi_id
    WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR li.item_type::text = sqlc.narg('resource_type')::text)
      AND (sqlc.narg('prodi_id')::uuid IS NULL OR li.prodi_id = sqlc.narg('prodi_id')::uuid)
      AND (sqlc.narg('year')::smallint IS NULL OR li.year = sqlc.narg('year')::smallint)
      AND (
          sqlc.narg('q')::text IS NULL
          OR li.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
          OR li.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR li.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR coalesce(li.isbn, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      )

    UNION ALL

    SELECT
        j.id,
        'journal'::text AS resource_type,
        j.title::text AS title,
        j.authors::text AS author,
        j.year,
        j.prodi_id,
        p.name::text AS prodi_name,
        left(coalesce(j.abstract, ''), 180)::text AS snippet,
        TRUE AS is_downloadable,
        j.view_count,
        j.download_count,
        j.created_at,
        CASE WHEN sqlc.narg('q')::text IS NULL THEN 0::real
             ELSE ts_rank(j.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END AS rank
    FROM journals j
    JOIN prodi p ON p.id = j.prodi_id
    WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'journal')
      AND (sqlc.narg('prodi_id')::uuid IS NULL OR j.prodi_id = sqlc.narg('prodi_id')::uuid)
      AND (sqlc.narg('year')::smallint IS NULL OR j.year = sqlc.narg('year')::smallint)
      AND (
          sqlc.narg('q')::text IS NULL
          OR j.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
          OR j.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR j.authors ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR coalesce(j.doi, '') ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      )

    UNION ALL

    SELECT
        t.id,
        'thesis'::text AS resource_type,
        t.title::text AS title,
        t.author_name::text AS author,
        t.graduation_year AS year,
        t.prodi_id,
        p.name::text AS prodi_name,
        left(coalesce(t.abstract, ''), 180)::text AS snippet,
        t.is_downloadable,
        t.view_count,
        t.download_count,
        t.created_at,
        CASE WHEN sqlc.narg('q')::text IS NULL THEN 0::real
             ELSE ts_rank(t.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END AS rank
    FROM theses t
    JOIN prodi p ON p.id = t.prodi_id
    WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'thesis')
      AND (sqlc.narg('prodi_id')::uuid IS NULL OR t.prodi_id = sqlc.narg('prodi_id')::uuid)
      AND (sqlc.narg('year')::smallint IS NULL OR t.graduation_year = sqlc.narg('year')::smallint)
      AND (
          sqlc.narg('q')::text IS NULL
          OR t.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
          OR t.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR t.author_name ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          OR t.nim ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      )

    UNION ALL

    SELECT
        d.id,
        'download'::text AS resource_type,
        d.title::text AS title,
        coalesce(d.version_label, '')::text AS author,
        EXTRACT(YEAR FROM d.created_at)::smallint AS year,
        NULL::uuid AS prodi_id,
        NULL::text AS prodi_name,
        left(coalesce(d.description, ''), 180)::text AS snippet,
        TRUE AS is_downloadable,
        0::integer AS view_count,
        d.download_count,
        d.created_at,
        CASE WHEN sqlc.narg('q')::text IS NULL THEN 0::real
             ELSE ts_rank(d.search_vector, plainto_tsquery('simple', sqlc.narg('q')::text)) END AS rank
    FROM downloads d
    WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'download')
      AND sqlc.narg('prodi_id')::uuid IS NULL
      AND (sqlc.narg('year')::smallint IS NULL OR EXTRACT(YEAR FROM d.created_at)::smallint = sqlc.narg('year')::smallint)
      AND (
          sqlc.narg('q')::text IS NULL
          OR d.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
          OR d.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
      )
)
SELECT
    id, resource_type, title, author, year, prodi_name, snippet,
    is_downloadable, view_count, download_count, created_at
FROM combined
ORDER BY
    CASE WHEN sqlc.arg('sort')::text = 'relevance' AND sqlc.narg('q')::text IS NOT NULL THEN rank END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_views' THEN view_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'popular_downloads' THEN download_count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort')::text = 'oldest' THEN created_at END ASC NULLS LAST,
    created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountGlobalSearch :one
SELECT (
    (
        SELECT COUNT(*)
        FROM library_items li
        WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR li.item_type::text = sqlc.narg('resource_type')::text)
          AND (sqlc.narg('prodi_id')::uuid IS NULL OR li.prodi_id = sqlc.narg('prodi_id')::uuid)
          AND (sqlc.narg('year')::smallint IS NULL OR li.year = sqlc.narg('year')::smallint)
          AND (
              sqlc.narg('q')::text IS NULL
              OR li.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
              OR li.title ILIKE '%' || sqlc.narg('q')::text || '%'
              OR li.author_name ILIKE '%' || sqlc.narg('q')::text || '%'
              OR coalesce(li.isbn, '') ILIKE '%' || sqlc.narg('q')::text || '%'
          )
    ) +
    (
        SELECT COUNT(*)
        FROM journals j
        WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'journal')
          AND (sqlc.narg('prodi_id')::uuid IS NULL OR j.prodi_id = sqlc.narg('prodi_id')::uuid)
          AND (sqlc.narg('year')::smallint IS NULL OR j.year = sqlc.narg('year')::smallint)
          AND (
              sqlc.narg('q')::text IS NULL
              OR j.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
              OR j.title ILIKE '%' || sqlc.narg('q')::text || '%'
              OR j.authors ILIKE '%' || sqlc.narg('q')::text || '%'
              OR coalesce(j.doi, '') ILIKE '%' || sqlc.narg('q')::text || '%'
          )
    ) +
    (
        SELECT COUNT(*)
        FROM theses t
        WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'thesis')
          AND (sqlc.narg('prodi_id')::uuid IS NULL OR t.prodi_id = sqlc.narg('prodi_id')::uuid)
          AND (sqlc.narg('year')::smallint IS NULL OR t.graduation_year = sqlc.narg('year')::smallint)
          AND (
              sqlc.narg('q')::text IS NULL
              OR t.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
              OR t.title ILIKE '%' || sqlc.narg('q')::text || '%'
              OR t.author_name ILIKE '%' || sqlc.narg('q')::text || '%'
              OR t.nim ILIKE '%' || sqlc.narg('q')::text || '%'
          )
    ) +
    (
        SELECT COUNT(*)
        FROM downloads d
        WHERE (sqlc.narg('resource_type')::text IS NULL OR sqlc.narg('resource_type')::text = 'all' OR sqlc.narg('resource_type')::text = 'download')
          AND sqlc.narg('prodi_id')::uuid IS NULL
          AND (sqlc.narg('year')::smallint IS NULL OR EXTRACT(YEAR FROM d.created_at)::smallint = sqlc.narg('year')::smallint)
          AND (
              sqlc.narg('q')::text IS NULL
              OR d.search_vector @@ plainto_tsquery('simple', sqlc.narg('q')::text)
              OR d.title ILIKE '%' || replace(replace(replace(sqlc.narg('q')::text, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
          )
    )
)::bigint AS total;
