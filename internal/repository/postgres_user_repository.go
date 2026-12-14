package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"practice/internal/model"
)

var _ model.IUserRepository = (*PostgresUserRepository)(nil)

type PostgresUserRepository struct{ db *pgxpool.Pool }

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, u model.User) (model.User, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, age)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, email, password_hash, role, age`,
		u.Name, u.Email, u.PasswordHash, u.Role, u.Age).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Age)
	if err != nil {
		return model.User{}, translateDBError(err)
	}
	return u, nil
}

func (r *PostgresUserRepository) List(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, email, password_hash, role, age FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]model.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *PostgresUserRepository) ListPage(ctx context.Context, q model.UserListQuery) (model.UserPage, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
	order := "ASC"
	if q.Order == "desc" {
		order = "DESC"
	}
	sortColumn := "id"
	if q.Sort == "name" {
		sortColumn = "name"
	}
	if q.Sort == "email" {
		sortColumn = "email"
	}
	filter := ""
	args := []any{}
	if q.Email != "" {
		args = append(args, "%"+strings.ToLower(q.Email)+"%")
		filter = " WHERE lower(email) LIKE $1"
	}
	var total int
	if err := r.db.QueryRow(ctx, "SELECT count(*) FROM users"+filter, args...).Scan(&total); err != nil {
		return model.UserPage{}, err
	}
	args = append(args, q.PageSize, (q.Page-1)*q.PageSize)
	query := fmt.Sprintf("SELECT id, name, email, password_hash, role, age FROM users%s ORDER BY %s %s LIMIT $%d OFFSET $%d", filter, sortColumn, order, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return model.UserPage{}, err
	}
	defer rows.Close()
	users := make([]model.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return model.UserPage{}, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return model.UserPage{}, err
	}
	totalPages := (total + q.PageSize - 1) / q.PageSize
	if totalPages == 0 {
		totalPages = 1
	}
	return model.UserPage{Users: users, Page: q.Page, PageSize: q.PageSize, Total: total, TotalPages: totalPages}, nil
}

func (r *PostgresUserRepository) Get(ctx context.Context, id string) (model.User, error) {
	return r.get(ctx, `SELECT id, name, email, password_hash, role, age FROM users WHERE id = $1::bigint`, id)
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return r.get(ctx, `SELECT id, name, email, password_hash, role, age FROM users WHERE lower(email) = lower($1)`, email)
}

func (r *PostgresUserRepository) Update(ctx context.Context, id string, u model.User) (model.User, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE users SET name = $1, email = $2, age = $3, updated_at = NOW()
		WHERE id = $4::bigint
		RETURNING id, name, email, password_hash, role, age`, u.Name, u.Email, u.Age, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Age)
	if err != nil {
		return model.User{}, translateDBError(err)
	}
	return u, nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1::bigint`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return model.ErrUserNotFound
	}
	return nil
}

func (r *PostgresUserRepository) UpdateRole(ctx context.Context, id, role string) (model.User, error) {
	var u model.User
	err := r.db.QueryRow(ctx, `UPDATE users SET role = $1, updated_at = NOW() WHERE id = $2::bigint RETURNING id, name, email, password_hash, role, age`, role, id).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Age)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	return u, err
}

func (r *PostgresUserRepository) get(ctx context.Context, query, value string) (model.User, error) {
	u, err := scanUser(r.db.QueryRow(ctx, query, value))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	return u, err
}

type rowScanner interface{ Scan(...any) error }

func scanUser(row rowScanner) (model.User, error) {
	var u model.User
	var id int64
	err := row.Scan(&id, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Age)
	if err == nil {
		u.ID = strconv.FormatInt(id, 10)
	}
	return u, err
}

func translateDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w", model.ErrEmailTaken)
	}
	return err
}

var _ model.RefreshTokenStore = (*PostgresRefreshTokenStore)(nil)

type PostgresRefreshTokenStore struct{ db *pgxpool.Pool }

func NewPostgresRefreshTokenStore(db *pgxpool.Pool) *PostgresRefreshTokenStore {
	return &PostgresRefreshTokenStore{db: db}
}

func (r *PostgresRefreshTokenStore) Create(ctx context.Context, session model.RefreshSession) error {
	userID, err := strconv.ParseInt(session.UserID, 10, 64)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `INSERT INTO refresh_sessions (id, session_id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`, session.ID, session.SessionID, userID, session.TokenHash, session.ExpiresAt)
	return err
}

func (r *PostgresRefreshTokenStore) GetActiveByHash(ctx context.Context, hash string) (model.RefreshSession, error) {
	var session model.RefreshSession
	var userID int64
	err := r.db.QueryRow(ctx, `SELECT id, session_id, user_id, token_hash, expires_at FROM refresh_sessions WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()`, hash).Scan(&session.ID, &session.SessionID, &userID, &session.TokenHash, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.RefreshSession{}, model.ErrUnauthorized
	}
	session.UserID = strconv.FormatInt(userID, 10)
	return session, err
}

func (r *PostgresRefreshTokenStore) Rotate(ctx context.Context, oldHash string, replacement model.RefreshSession) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var oldID string
	err = tx.QueryRow(ctx, `SELECT id FROM refresh_sessions WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW() FOR UPDATE`, oldHash).Scan(&oldID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	userID, err := strconv.ParseInt(replacement.UserID, 10, 64)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO refresh_sessions (id, session_id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4, $5)`, replacement.ID, replacement.SessionID, userID, replacement.TokenHash, replacement.ExpiresAt); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE refresh_sessions SET revoked_at = $1, replaced_by = $2 WHERE id = $3`, time.Now(), replacement.ID, oldID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRefreshTokenStore) RevokeBySessionID(ctx context.Context, sessionID string) error {
	_, err := r.db.Exec(ctx, `UPDATE refresh_sessions SET revoked_at = COALESCE(revoked_at, NOW()) WHERE session_id = $1`, sessionID)
	return err
}
