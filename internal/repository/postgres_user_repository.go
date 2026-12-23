package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	dbmodel "practice/internal/constant/model/db"
	"practice/internal/model"
)

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *dbmodel.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool, queries: dbmodel.New(pool)}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	created, err := r.queries.CreateUser(ctx, dbmodel.CreateUserParams{
		Name: user.Name, Email: user.Email, PasswordHash: user.PasswordHash,
		Role: user.Role, Age: int32(user.Age),
	})
	if err != nil {
		return model.User{}, translatePostgresError(err)
	}
	return model.User{ID: created.ID, Name: created.Name, Email: created.Email, PasswordHash: created.PasswordHash, Role: created.Role, Age: int(created.Age)}, nil
}

func (r *PostgresRepository) ListUsersPage(ctx context.Context, query model.UserListQuery) (model.UserPage, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	if query.Sort == "" {
		query.Sort = "id"
	}
	if query.Order == "" {
		query.Order = "asc"
	}
	email := pgtype.Text{String: query.Email, Valid: query.Email != ""}
	total, err := r.queries.CountUsers(ctx, email)
	if err != nil {
		return model.UserPage{}, err
	}
	rows, err := r.queries.ListUsersPage(ctx, dbmodel.ListUsersPageParams{
		Email: email, Sort: query.Sort, SortOrder: query.Order,
		OffsetRows: int32((query.Page - 1) * query.PageSize), PageSize: int32(query.PageSize),
	})
	if err != nil {
		return model.UserPage{}, err
	}
	users := make([]model.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, model.User{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: row.PasswordHash, Role: row.Role, Age: int(row.Age)})
	}
	totalPages := (int(total) + query.PageSize - 1) / query.PageSize
	if totalPages == 0 {
		totalPages = 1
	}
	return model.UserPage{Users: users, Page: query.Page, PageSize: query.PageSize, Total: int(total), TotalPages: totalPages}, nil
}

func (r *PostgresRepository) GetUser(ctx context.Context, id string) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	row, err := r.queries.GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return model.User{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: row.PasswordHash, Role: row.Role, Age: int(row.Age)}, nil
}

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	row, err := r.queries.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return model.User{ID: row.ID, Name: row.Name, Email: row.Email, PasswordHash: row.PasswordHash, Role: row.Role, Age: int(row.Age)}, nil
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, id string, user model.User) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	updated, err := r.queries.UpdateUser(ctx, dbmodel.UpdateUserParams{Name: user.Name, Email: user.Email, Age: int32(user.Age), UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, translatePostgresError(err)
	}
	return model.User{ID: updated.ID, Name: updated.Name, Email: updated.Email, PasswordHash: updated.PasswordHash, Role: updated.Role, Age: int(updated.Age)}, nil
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, id string) error {
	userID, err := parseUUID(id)
	if err != nil {
		return err
	}
	result, err := r.queries.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return model.ErrUserNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateUserRole(ctx context.Context, id, role string) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	updated, err := r.queries.UpdateUserRole(ctx, dbmodel.UpdateUserRoleParams{Role: role, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return model.User{ID: updated.ID, Name: updated.Name, Email: updated.Email, PasswordHash: updated.PasswordHash, Role: updated.Role, Age: int(updated.Age)}, nil
}

func (r *PostgresRepository) CreateRefreshSession(ctx context.Context, session model.RefreshSession) error {
	userID, err := parseUUID(session.UserID)
	if err != nil {
		return err
	}
	return r.queries.CreateRefreshSession(ctx, dbmodel.CreateRefreshSessionParams{
		ID: session.ID, SessionID: session.SessionID, UserID: userID, TokenHash: session.TokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: session.ExpiresAt, Valid: true},
	})
}

func (r *PostgresRepository) GetActiveRefreshSessionByHash(ctx context.Context, tokenHash string) (model.RefreshSession, error) {
	session, err := r.queries.GetActiveRefreshSessionByHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.RefreshSession{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.RefreshSession{}, err
	}
	return model.RefreshSession{ID: session.ID, SessionID: session.SessionID, UserID: session.UserID, TokenHash: session.TokenHash, ExpiresAt: session.ExpiresAt.Time}, nil
}

func (r *PostgresRepository) RotateRefreshSession(ctx context.Context, oldHash string, replacement model.RefreshSession) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)
	oldID, err := queries.GetActiveRefreshSessionForUpdate(ctx, oldHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	userID, err := parseUUID(replacement.UserID)
	if err != nil {
		return err
	}
	if err := queries.CreateRefreshSession(ctx, dbmodel.CreateRefreshSessionParams{
		ID: replacement.ID, SessionID: replacement.SessionID, UserID: userID, TokenHash: replacement.TokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: replacement.ExpiresAt, Valid: true},
	}); err != nil {
		return err
	}
	if err := queries.RevokeRefreshSession(ctx, dbmodel.RevokeRefreshSessionParams{ReplacedBy: pgtype.Text{String: replacement.ID, Valid: true}, ID: oldID}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) RevokeRefreshSessionBySessionID(ctx context.Context, sessionID string) error {
	return r.queries.RevokeRefreshSessionBySessionID(ctx, sessionID)
}

func translatePostgresError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w", model.ErrEmailTaken)
	}
	return err
}
