-- name: GetFinancialSummary :one
SELECT
    CAST(COALESCE(SUM(amount) FILTER (WHERE type = 'income'), 0::float8) AS double precision) AS total_income,
    CAST(COALESCE(SUM(amount) FILTER (WHERE type = 'expense'), 0::float8) AS double precision) AS total_expenses,
    (
        COALESCE(SUM(amount) FILTER (WHERE type = 'income'), 0::float8)
        - COALESCE(SUM(amount) FILTER (WHERE type = 'expense'), 0::float8)
    )::float8 AS balance
FROM transactions
WHERE user_id = sqlc.arg(user_id)::uuid
  AND (sqlc.narg(from_date)::timestamptz IS NULL OR occurred_at >= sqlc.narg(from_date)::timestamptz)
  AND (sqlc.narg(to_date)::timestamptz IS NULL OR occurred_at < sqlc.narg(to_date)::timestamptz);

-- name: GetCategorySpending :many
SELECT
    c.id::text AS category_id,
    c.name AS category_name,
    COALESCE(SUM(t.amount), 0)::float8 AS total
FROM transactions AS t
JOIN categories AS c ON c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)::uuid
  AND t.type = 'expense'
  AND (sqlc.narg(from_date)::timestamptz IS NULL OR t.occurred_at >= sqlc.narg(from_date)::timestamptz)
  AND (sqlc.narg(to_date)::timestamptz IS NULL OR t.occurred_at < sqlc.narg(to_date)::timestamptz)
GROUP BY c.id, c.name
ORDER BY total DESC, category_name ASC;
