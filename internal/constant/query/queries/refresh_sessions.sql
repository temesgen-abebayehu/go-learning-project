-- name: CreateRefreshSession :exec
INSERT INTO refresh_sessions (id, session_id, user_id, token_hash, expires_at)
VALUES (
    sqlc.arg(id),
    sqlc.arg(session_id),
    sqlc.arg(user_id)::uuid,
    sqlc.arg(token_hash),
    sqlc.arg(expires_at)
);

-- name: GetActiveRefreshSessionByHash :one
SELECT id, session_id, user_id::text AS user_id, token_hash, expires_at
FROM refresh_sessions
WHERE token_hash = sqlc.arg(token_hash)
  AND revoked_at IS NULL
  AND expires_at > NOW();

-- name: GetActiveRefreshSessionForUpdate :one
SELECT id
FROM refresh_sessions
WHERE token_hash = sqlc.arg(token_hash)
  AND revoked_at IS NULL
  AND expires_at > NOW()
FOR UPDATE;

-- name: RevokeRefreshSession :exec
UPDATE refresh_sessions
SET revoked_at = NOW(),
    replaced_by = sqlc.arg(replaced_by)
WHERE id = sqlc.arg(id);

-- name: RevokeRefreshSessionBySessionID :exec
UPDATE refresh_sessions
SET revoked_at = COALESCE(revoked_at, NOW())
WHERE session_id = sqlc.arg(session_id);
