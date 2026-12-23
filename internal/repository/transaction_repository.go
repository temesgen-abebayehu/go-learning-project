package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"practice/internal/constant/model/db"
	"practice/internal/model"
)

type TransactionRepository struct {
	queries *db.Queries
}

func NewTransactionRepository(queries *db.Queries) model.ITransactionRepository {
	return &TransactionRepository{queries: queries}
}

func (s *TransactionRepository) CreateTransaction(ctx context.Context, transaction model.Transaction) (model.Transaction, error) {
	userID, err := parseUUID(transaction.UserID)
	if err != nil {
		return model.Transaction{}, err
	}
	categoryID, err := parseUUID(transaction.CategoryID)
	if err != nil {
		return model.Transaction{}, err
	}
	created, err := s.queries.CreateTransaction(ctx, db.CreateTransactionParams{
		UserID:      userID,
		CategoryID:  categoryID,
		Type:        string(transaction.Type),
		Amount:      transaction.Amount,
		Description: transaction.Description,
		OccurredAt:  pgtype.Timestamptz{Time: transaction.OccurredAt, Valid: true},
	})
	if err != nil {
		return model.Transaction{}, err
	}
	return model.Transaction{
		ID:          created.ID,
		UserID:      created.UserID,
		CategoryID:  created.CategoryID,
		Type:        model.TransactionType(created.Type),
		Amount:      created.Amount,
		Description: created.Description,
		OccurredAt:  created.OccurredAt.Time,
		CreatedAt:   created.CreatedAt.Time,
		UpdatedAt:   created.UpdatedAt.Time,
	}, nil
}

func (s *TransactionRepository) ListTransactions(ctx context.Context, userID string, query model.TransactionListQuery) (model.TransactionPage, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.TransactionPage{}, err
	}
	fromDate := pgtype.Timestamptz{Time: query.From, Valid: !query.From.IsZero()}
	toDate := pgtype.Timestamptz{Time: query.To, Valid: !query.To.IsZero()}
	categoryID := pgtype.UUID{}
	if query.CategoryID != "" {
		categoryID, err = parseUUID(query.CategoryID)
		if err != nil {
			return model.TransactionPage{}, err
		}
	}
	typeFilter := pgtype.Text{String: string(query.Type), Valid: query.Type != ""}
	count, err := s.queries.CountTransactions(ctx, db.CountTransactionsParams{
		UserID:     parsedUserID,
		FromDate:   fromDate,
		ToDate:     toDate,
		CategoryID: categoryID,
		Type:       typeFilter,
	})
	if err != nil {
		return model.TransactionPage{}, err
	}
	rows, err := s.queries.ListTransactions(ctx, db.ListTransactionsParams{
		UserID:     parsedUserID,
		FromDate:   fromDate,
		ToDate:     toDate,
		CategoryID: categoryID,
		Type:       typeFilter,
		Sort:       query.Sort,
		SortOrder:  query.Order,
		OffsetRows: int32((query.Page - 1) * query.PageSize),
		PageSize:   int32(query.PageSize),
	})
	if err != nil {
		return model.TransactionPage{}, err
	}
	transactions := make([]model.Transaction, 0, len(rows))
	for _, row := range rows {
		transactions = append(transactions, model.Transaction{
			ID:          row.ID,
			UserID:      row.UserID,
			CategoryID:  row.CategoryID,
			Type:        model.TransactionType(row.Type),
			Amount:      row.Amount,
			Description: row.Description,
			OccurredAt:  row.OccurredAt.Time,
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		})
	}
	totalPages := (int(count) + query.PageSize - 1) / query.PageSize
	if totalPages == 0 {
		totalPages = 1
	}
	return model.TransactionPage{
		Transactions: transactions,
		Page:         query.Page,
		PageSize:     query.PageSize,
		Total:        int(count),
		TotalPages:   totalPages,
	}, nil
}

func (s *TransactionRepository) GetTransaction(ctx context.Context, userID, transactionID string) (model.Transaction, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.Transaction{}, err
	}
	parsedTransactionID, err := parseUUID(transactionID)
	if err != nil {
		return model.Transaction{}, err
	}
	row, err := s.queries.GetTransaction(ctx, db.GetTransactionParams{
		TransactionID: parsedTransactionID,
		UserID:        parsedUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Transaction{}, model.ErrTransactionNotFound
	}
	if err != nil {
		return model.Transaction{}, err
	}
	return model.Transaction{
		ID:          row.ID,
		UserID:      row.UserID,
		CategoryID:  row.CategoryID,
		Type:        model.TransactionType(row.Type),
		Amount:      row.Amount,
		Description: row.Description,
		OccurredAt:  row.OccurredAt.Time,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (s *TransactionRepository) UpdateTransaction(ctx context.Context, userID string, transaction model.Transaction) (model.Transaction, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.Transaction{}, err
	}
	parsedTransactionID, err := parseUUID(transaction.ID)
	if err != nil {
		return model.Transaction{}, err
	}
	parsedCategoryID, err := parseUUID(transaction.CategoryID)
	if err != nil {
		return model.Transaction{}, err
	}
	updated, err := s.queries.UpdateTransaction(ctx, db.UpdateTransactionParams{
		CategoryID:    parsedCategoryID,
		Type:          string(transaction.Type),
		Amount:        transaction.Amount,
		Description:   transaction.Description,
		OccurredAt:    pgtype.Timestamptz{Time: transaction.OccurredAt, Valid: true},
		TransactionID: parsedTransactionID,
		UserID:        parsedUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Transaction{}, model.ErrTransactionNotFound
	}
	if err != nil {
		return model.Transaction{}, err
	}
	return model.Transaction{
		ID:          updated.ID,
		UserID:      updated.UserID,
		CategoryID:  updated.CategoryID,
		Type:        model.TransactionType(updated.Type),
		Amount:      updated.Amount,
		Description: updated.Description,
		OccurredAt:  updated.OccurredAt.Time,
		CreatedAt:   updated.CreatedAt.Time,
		UpdatedAt:   updated.UpdatedAt.Time,
	}, nil
}

func (s *TransactionRepository) DeleteTransaction(ctx context.Context, userID, transactionID string) error {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return err
	}
	parsedTransactionID, err := parseUUID(transactionID)
	if err != nil {
		return err
	}
	result, err := s.queries.DeleteTransaction(ctx, db.DeleteTransactionParams{
		TransactionID: parsedTransactionID,
		UserID:        parsedUserID,
	})
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return model.ErrTransactionNotFound
	}
	return nil
}
