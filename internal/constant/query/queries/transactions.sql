-- name: CreateTransaction :one
INSERT INTO transactions (
    user_id,
    category_id,
    type,
    amount,
    description,
    occurred_at
)
VALUES (
    sqlc.arg(user_id)::uuid,
    sqlc.arg(category_id)::uuid,
    sqlc.arg(type),
    sqlc.arg(amount),
    sqlc.arg(description),
    sqlc.arg(occurred_at)
)
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    category_id::text AS category_id,
    type,
    amount,
    description,
    occurred_at,
    created_at,
    updated_at;

-- name: CountTransactions :one
SELECT COUNT(*)::int
FROM transactions
WHERE user_id = sqlc.arg(user_id)::uuid
  AND (sqlc.narg(from_date)::timestamptz IS NULL OR occurred_at >= sqlc.narg(from_date)::timestamptz)
  AND (sqlc.narg(to_date)::timestamptz IS NULL OR occurred_at < sqlc.narg(to_date)::timestamptz)
  AND (sqlc.narg(category_id)::uuid IS NULL OR category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type)::text);

-- name: ListTransactions :many
SELECT
    id::text AS id,
    user_id::text AS user_id,
    category_id::text AS category_id,
    type,
    amount,
    description,
    occurred_at,
    created_at,
    updated_at
FROM transactions
WHERE user_id = sqlc.arg(user_id)::uuid
  AND (sqlc.narg(from_date)::timestamptz IS NULL OR occurred_at >= sqlc.narg(from_date)::timestamptz)
  AND (sqlc.narg(to_date)::timestamptz IS NULL OR occurred_at < sqlc.narg(to_date)::timestamptz)
  AND (sqlc.narg(category_id)::uuid IS NULL OR category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type)::text)
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'occurred_at' AND sqlc.arg(sort_order)::text = 'asc' THEN occurred_at END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'occurred_at' AND sqlc.arg(sort_order)::text = 'desc' THEN occurred_at END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'amount' AND sqlc.arg(sort_order)::text = 'asc' THEN amount END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'amount' AND sqlc.arg(sort_order)::text = 'desc' THEN amount END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'created_at' AND sqlc.arg(sort_order)::text = 'asc' THEN created_at END ASC,
    CASE WHEN sqlc.arg(sort)::text = 'created_at' AND sqlc.arg(sort_order)::text = 'desc' THEN created_at END DESC,
    id ASC
LIMIT sqlc.arg(page_size)
OFFSET sqlc.arg(offset_rows);

-- name: GetTransaction :one
SELECT
    id::text AS id,
    user_id::text AS user_id,
    category_id::text AS category_id,
    type,
    amount,
    description,
    occurred_at,
    created_at,
    updated_at
FROM transactions
WHERE id = sqlc.arg(transaction_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;

-- name: UpdateTransaction :one
UPDATE transactions
SET category_id = sqlc.arg(category_id)::uuid,
    type = sqlc.arg(type),
    amount = sqlc.arg(amount),
    description = sqlc.arg(description),
    occurred_at = sqlc.arg(occurred_at),
    updated_at = NOW()
WHERE id = sqlc.arg(transaction_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    category_id::text AS category_id,
    type,
    amount,
    description,
    occurred_at,
    created_at,
    updated_at;

-- name: DeleteTransaction :execresult
DELETE FROM transactions
WHERE id = sqlc.arg(transaction_id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;
