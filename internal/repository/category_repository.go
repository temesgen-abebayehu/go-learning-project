package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"practice/internal/constant/model/db"
	"practice/internal/model"
)

type CategoryRepository struct {
	queries *db.Queries
}

func NewCategoryRepository(queries *db.Queries) model.ICategoryRepository {
	return &CategoryRepository{queries: queries}
}

func (s *CategoryRepository) CreateCategory(ctx context.Context, category model.Category) (model.Category, error) {
	userID, err := parseUUID(category.UserID)
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	created, err := s.queries.CreateCategory(ctx, db.CreateCategoryParams{
		UserID: userID,
		Name:   category.Name,
	})
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	return model.Category{
		ID:        created.ID,
		UserID:    created.UserID,
		Name:      created.Name,
		CreatedAt: created.CreatedAt.Time,
		UpdatedAt: created.UpdatedAt.Time,
	}, nil
}

func (s *CategoryRepository) ListCategories(ctx context.Context, userID string) ([]model.Category, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListCategories(ctx, parsedUserID)
	if err != nil {
		return nil, err
	}
	categories := make([]model.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, model.Category{
			ID:        row.ID,
			UserID:    row.UserID,
			Name:      row.Name,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}
	return categories, nil
}

func (s *CategoryRepository) GetCategory(ctx context.Context, userID, categoryID string) (model.Category, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	parsedCategoryID, err := parseUUID(categoryID)
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	row, err := s.queries.GetCategory(ctx, db.GetCategoryParams{
		CategoryID: parsedCategoryID,
		UserID:     parsedUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Category{}, model.ErrCategoryNotFound
	}
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	return model.Category{
		ID:        row.ID,
		UserID:    row.UserID,
		Name:      row.Name,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (s *CategoryRepository) UpdateCategory(ctx context.Context, userID string, category model.Category) (model.Category, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.Category{}, err
	}
	parsedCategoryID, err := parseUUID(category.ID)
	if err != nil {
		return model.Category{}, err
	}
	updated, err := s.queries.UpdateCategory(ctx, db.UpdateCategoryParams{
		Name:       category.Name,
		CategoryID: parsedCategoryID,
		UserID:     parsedUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Category{}, model.ErrCategoryNotFound
	}
	if err != nil {
		return model.Category{}, translateCategoryDatabaseError(err)
	}
	return model.Category{
		ID:        updated.ID,
		UserID:    updated.UserID,
		Name:      updated.Name,
		CreatedAt: updated.CreatedAt.Time,
		UpdatedAt: updated.UpdatedAt.Time,
	}, nil
}

func (s *CategoryRepository) DeleteCategory(ctx context.Context, userID, categoryID string) error {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return translateCategoryDatabaseError(err)
	}
	parsedCategoryID, err := parseUUID(categoryID)
	if err != nil {
		return err
	}
	result, err := s.queries.DeleteCategory(ctx, db.DeleteCategoryParams{
		CategoryID: parsedCategoryID,
		UserID:     parsedUserID,
	})
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return model.ErrCategoryNotFound
	}
	return nil
}

func parseUUID(value string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(value); err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: invalid UUID %q", model.ErrInvalidInput, value)
	}
	return id, nil
}

func translateCategoryDatabaseError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.ErrCategoryNameTaken
	}
	return err
}
