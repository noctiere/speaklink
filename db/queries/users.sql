-- name: CreateUser :one
INSERT INTO users (
    id,
    role, 
    email, 
    password_hash, 
    full_name, 
    phone_number, 
    date_of_birth, 
    parent_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING id, role, status, email,full_name, phone_number, date_of_birth, parent_id, created_at, updated_at;


-- name: GetUserByEmailForLogin :one
-- STRICTLY FOR AUTH: This is the only query that should return the password_hash.
SELECT id, role, status, password_hash 
FROM users 
WHERE email = $1 LIMIT 1;


-- name: GetUserByID :one
SELECT id, role, status, email, full_name, phone_number, date_of_birth, parent_id, created_at, updated_at
FROM users
WHERE id = $1 LIMIT 1;


-- name: ListUsers :many
SELECT id, role, status, email, full_name, phone_number, date_of_birth, parent_id, created_at, updated_at
FROM users
ORDER BY created_at ASC
LIMIT $1 OFFSET $2;

-- name: ListUsersByRole :many
SELECT id, role, status, email, full_name, phone_number, date_of_birth
FROM users
WHERE role = $1
ORDER BY full_name ASC
LIMIT $2 OFFSET $3;


-- name: PatchUser :one
-- Using sqlc.narg() allows for partial updates. 
-- If Go code passes a nil pointer for phone_number, it keeps the existing database value.
UPDATE users
SET 
    role = COALESCE(sqlc.narg('role'), role),
    status = COALESCE(sqlc.narg('status'), status),
    email = COALESCE(sqlc.narg('email'), email),
    full_name = COALESCE(sqlc.narg('full_name'), full_name),
    phone_number = COALESCE(sqlc.narg('phone_number'), phone_number),
    date_of_birth = COALESCE(sqlc.narg('date_of_birth'), date_of_birth),
    parent_id = COALESCE(sqlc.narg('parent_id'), parent_id),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING id, role, status, email, full_name, phone_number, date_of_birth, parent_id, created_at, updated_at;


-- name: SearchUsersByName :many
-- It uses ILIKE for case-insensitive matching and limits the payload.
SELECT id, role, status, email, full_name, phone_number
FROM users
WHERE full_name ILIKE $1 || '%'
ORDER BY full_name ASC
LIMIT $2;


-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;


-- name: SoftDeleteUser :exec
UPDATE users
SET 
    status = 'archived',
    updated_at = NOW()
WHERE id = $1;


-- name: ReactivateUser :exec
UPDATE users
SET 
    status = 'active',
    updated_at = NOW()
WHERE id = $1;