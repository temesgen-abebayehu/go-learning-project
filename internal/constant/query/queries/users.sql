-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, role, age)
VALUES (
    sqlc.arg(name),
    sqlc.arg(email),
    sqlc.arg(password_hash),
    sqlc.arg(role),
    sqlc.arg(age)
)
RETURNING id::text AS id, name, email, password_hash, role, age;

-- name: CountUsers :one
SELECT COUNT(*)::int
FROM users
WHERE sqlc.narg(email)::text IS NULL
   OR lower(email) LIKE '%' || lower(sqlc.narg(email)::text) || '%';

-- name: ListUsersPage :many
SELECT id::text AS id, name, email, password_hash, role, age
FROM users
WHERE sqlc.narg(email)::text IS NULL
   OR lower(email) LIKE '%' || lower(sqlc.narg(email)::text) || '%'
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'id' AND sqlc.arg(sort_order)::text = 'asc' THEN id END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'id' AND sqlc.arg(sort_order)::text = 'desc' THEN id END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'name' AND sqlc.arg(sort_order)::text = 'asc' THEN name END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'name' AND sqlc.arg(sort_order)::text = 'desc' THEN name END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'email' AND sqlc.arg(sort_order)::text = 'asc' THEN email END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'email' AND sqlc.arg(sort_order)::text = 'desc' THEN email END DESC,
    id ASC
LIMIT sqlc.arg(page_size)
OFFSET sqlc.arg(offset_rows);

-- name: GetUser :one
SELECT id::text AS id, name, email, password_hash, role, age
FROM users
WHERE id = sqlc.arg(user_id)::uuid;

-- name: FindUserByEmail :one
SELECT id::text AS id, name, email, password_hash, role, age
FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: UpdateUser :one
UPDATE users
SET name = sqlc.arg(name),
    email = sqlc.arg(email),
    age = sqlc.arg(age),
    updated_at = NOW()
WHERE id = sqlc.arg(user_id)::uuid
RETURNING id::text AS id, name, email, password_hash, role, age;

-- name: DeleteUser :execresult
DELETE FROM users
WHERE id = sqlc.arg(user_id)::uuid;

-- name: UpdateUserRole :one
UPDATE users
SET role = sqlc.arg(role),
    updated_at = NOW()
WHERE id = sqlc.arg(user_id)::uuid
RETURNING id::text AS id, name, email, password_hash, role, age;
