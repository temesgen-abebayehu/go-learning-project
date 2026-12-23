package model

import (
	"context"
	"time"
)

type ICategoryRepository interface {
	CreateCategory(ctx context.Context, category Category) (Category, error)
	ListCategories(ctx context.Context, userID string) ([]Category, error)
	GetCategory(ctx context.Context, userID, categoryID string) (Category, error)
	UpdateCategory(ctx context.Context, userID string, category Category) (Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID string) error
}

type ITransactionRepository interface {
	CreateTransaction(ctx context.Context, transaction Transaction) (Transaction, error)
	ListTransactions(ctx context.Context, userID string, query TransactionListQuery) (TransactionPage, error)
	GetTransaction(ctx context.Context, userID, transactionID string) (Transaction, error)
	UpdateTransaction(ctx context.Context, userID string, transaction Transaction) (Transaction, error)
	DeleteTransaction(ctx context.Context, userID, transactionID string) error
}

type IAnalyticsRepository interface {
	GetFinancialSummary(ctx context.Context, userID string, from, to time.Time) (FinancialSummary, error)
	GetCategorySpending(ctx context.Context, userID string, from, to time.Time) ([]CategorySpending, error)
}

type ICategoryService interface {
	CreateCategory(ctx context.Context, userID string, category Category) (Category, error)
	ListCategories(ctx context.Context, userID string) ([]Category, error)
	GetCategory(ctx context.Context, userID, categoryID string) (Category, error)
	UpdateCategory(ctx context.Context, userID string, category Category) (Category, error)
	DeleteCategory(ctx context.Context, userID, categoryID string) error
}

type ITransactionService interface {
	CreateTransaction(ctx context.Context, userID string, transaction Transaction) (Transaction, error)
	ListTransactions(ctx context.Context, userID string, query TransactionListQuery) (TransactionPage, error)
	GetTransaction(ctx context.Context, userID, transactionID string) (Transaction, error)
	UpdateTransaction(ctx context.Context, userID string, transaction Transaction) (Transaction, error)
	DeleteTransaction(ctx context.Context, userID, transactionID string) error
}

type IAnalyticsService interface {
	GetFinancialSummary(ctx context.Context, userID string, from, to time.Time) (FinancialSummary, error)
	GetCategorySpending(ctx context.Context, userID string, from, to time.Time) ([]CategorySpending, error)
}
