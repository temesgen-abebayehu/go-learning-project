-- name: CreateCategory :one
INSERT INTO categories (user_id, name)
VALUES (sqlc.arg(user_id)::uuid, sqlc.arg(name))
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at;

-- name: ListCategories :many
SELECT
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at
FROM categories
WHERE user_id = sqlc.arg(user_id)::uuid
ORDER BY name ASC;

-- name: GetCategory :one
SELECT
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at
FROM categories
WHERE id = sqlc.arg(category_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;

-- name: UpdateCategory :one
UPDATE categories
SET name = sqlc.arg(name),
    updated_at = NOW()
WHERE id = sqlc.arg(category_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at;

-- name: DeleteCategory :execresult
DELETE FROM categories
WHERE id = sqlc.arg(category_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;
