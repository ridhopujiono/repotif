-- name: GetUserByID :one
SELECT id, name, email, identifier, password_hash, role, prodi_id, is_active, created_at, updated_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserByIdentifierOrEmail :one
SELECT id, name, email, identifier, password_hash, role, prodi_id, is_active, created_at, updated_at
FROM users
WHERE LOWER(email) = LOWER($1) OR LOWER(identifier) = LOWER($1)
LIMIT 1;

-- name: ListUsers :many
SELECT u.id, u.name, u.email, u.identifier, u.role, u.prodi_id, p.name AS prodi_name, u.is_active, u.created_at, u.updated_at
FROM users u
LEFT JOIN prodi p ON p.id = u.prodi_id
WHERE (sqlc.narg('role')::user_role IS NULL OR u.role = sqlc.narg('role')::user_role)
  AND (sqlc.narg('is_active')::boolean IS NULL OR u.is_active = sqlc.narg('is_active')::boolean)
  AND (
    sqlc.narg('q')::text IS NULL
    OR sqlc.narg('q')::text = ''
    OR u.name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.identifier ILIKE '%' || sqlc.narg('q')::text || '%'
  )
ORDER BY u.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*)
FROM users u
WHERE (sqlc.narg('role')::user_role IS NULL OR u.role = sqlc.narg('role')::user_role)
  AND (sqlc.narg('is_active')::boolean IS NULL OR u.is_active = sqlc.narg('is_active')::boolean)
  AND (
    sqlc.narg('q')::text IS NULL
    OR sqlc.narg('q')::text = ''
    OR u.name ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.email ILIKE '%' || sqlc.narg('q')::text || '%'
    OR u.identifier ILIKE '%' || sqlc.narg('q')::text || '%'
  );

-- name: CreateUser :one
INSERT INTO users (name, email, identifier, password_hash, role, prodi_id, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, name, email, identifier, password_hash, role, prodi_id, is_active, created_at, updated_at;

-- name: UpdateUser :one
UPDATE users
SET name = $2,
    email = $3,
    identifier = $4,
    role = $5,
    prodi_id = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING id, name, email, identifier, password_hash, role, prodi_id, is_active, created_at, updated_at;

-- name: UpdateUserStatus :one
UPDATE users
SET is_active = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING id, name, email, identifier, password_hash, role, prodi_id, is_active, created_at, updated_at;

-- name: UpdateUserPassword :one
UPDATE users
SET password_hash = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING id;
