-- name: ListProdi :many
SELECT id, code, name, created_at, updated_at
FROM prodi
ORDER BY code ASC;

-- name: GetProdiByID :one
SELECT id, code, name, created_at, updated_at
FROM prodi
WHERE id = $1
LIMIT 1;

-- name: GetProdiByCode :one
SELECT id, code, name, created_at, updated_at
FROM prodi
WHERE UPPER(code) = UPPER($1)
LIMIT 1;

-- name: CreateProdi :one
INSERT INTO prodi (code, name)
VALUES ($1, $2)
RETURNING id, code, name, created_at, updated_at;

-- name: UpdateProdi :one
UPDATE prodi
SET code = $2,
    name = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING id, code, name, created_at, updated_at;

-- name: DeleteProdi :execrows
DELETE FROM prodi
WHERE id = $1;

-- name: ListCourses :many
SELECT c.id, c.prodi_id, p.code AS prodi_code, p.name AS prodi_name, c.code, c.name, c.semester, c.created_at, c.updated_at
FROM courses c
JOIN prodi p ON p.id = c.prodi_id
WHERE (sqlc.narg('prodi_id')::uuid IS NULL OR c.prodi_id = sqlc.narg('prodi_id')::uuid)
  AND (sqlc.narg('semester')::smallint IS NULL OR c.semester = sqlc.narg('semester')::smallint)
ORDER BY c.semester ASC, c.code ASC;

-- name: GetCourseByID :one
SELECT c.id, c.prodi_id, p.code AS prodi_code, p.name AS prodi_name, c.code, c.name, c.semester, c.created_at, c.updated_at
FROM courses c
JOIN prodi p ON p.id = c.prodi_id
WHERE c.id = $1
LIMIT 1;

-- name: CreateCourse :one
INSERT INTO courses (prodi_id, code, name, semester)
VALUES ($1, $2, $3, $4)
RETURNING id, prodi_id, code, name, semester, created_at, updated_at;

-- name: UpdateCourse :one
UPDATE courses
SET prodi_id = $2,
    code = $3,
    name = $4,
    semester = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING id, prodi_id, code, name, semester, created_at, updated_at;

-- name: DeleteCourse :execrows
DELETE FROM courses
WHERE id = $1;

-- name: ListAnnouncements :many
SELECT a.id, a.title, a.content, a.is_published, a.created_by, u.name AS author_name, a.created_at, a.updated_at
FROM announcements a
JOIN users u ON u.id = a.created_by
WHERE (sqlc.narg('is_published')::boolean IS NULL OR a.is_published = sqlc.narg('is_published')::boolean)
ORDER BY a.created_at DESC;

-- name: GetAnnouncementByID :one
SELECT id, title, content, is_published, created_by, created_at, updated_at
FROM announcements
WHERE id = $1
LIMIT 1;

-- name: CreateAnnouncement :one
INSERT INTO announcements (title, content, is_published, created_by)
VALUES ($1, $2, $3, $4)
RETURNING id, title, content, is_published, created_by, created_at, updated_at;

-- name: UpdateAnnouncement :one
UPDATE announcements
SET title = $2,
    content = $3,
    is_published = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING id, title, content, is_published, created_by, created_at, updated_at;

-- name: DeleteAnnouncement :execrows
DELETE FROM announcements
WHERE id = $1;
