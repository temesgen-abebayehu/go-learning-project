package service

import (
	"context"
	"fmt"
	"strings"

	"practice/internal/model"
)

type TransactionService struct {
	repository         model.ITransactionRepository
	categoryRepository model.ICategoryRepository
}

func NewTransactionService(repository model.ITransactionRepository, categoryRepository model.ICategoryRepository) model.ITransactionService {
	return &TransactionService{
		repository:         repository,
		categoryRepository: categoryRepository,
	}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, userID string, transaction model.Transaction) (model.Transaction, error) {
	transaction.UserID = userID
	transaction.Description = strings.TrimSpace(transaction.Description)
	if userID == "" {
		return model.Transaction{}, invalidTransactionInput("user ID is required")
	}
	if transaction.CategoryID == "" {
		return model.Transaction{}, invalidTransactionInput("category ID is required")
	}
	if transaction.Amount <= 0 {
		return model.Transaction{}, invalidTransactionInput("amount must be greater than zero")
	}
	if transaction.Type != model.TransactionTypeIncome && transaction.Type != model.TransactionTypeExpense {
		return model.Transaction{}, invalidTransactionInput("transaction type must be income or expense")
	}
	if transaction.OccurredAt.IsZero() {
		return model.Transaction{}, invalidTransactionInput("occurred_at is required")
	}
	if _, err := s.categoryRepository.GetCategory(ctx, userID, transaction.CategoryID); err != nil {
		return model.Transaction{}, err
	}
	return s.repository.CreateTransaction(ctx, transaction)
}

func (s *TransactionService) ListTransactions(ctx context.Context, userID string, query model.TransactionListQuery) (model.TransactionPage, error) {
	if userID == "" {
		return model.TransactionPage{}, invalidTransactionInput("user ID is required")
	}
	if query.Page < 1 || query.PageSize < 1 || query.PageSize > 100 {
		return model.TransactionPage{}, invalidTransactionInput("page must be positive and page size must be between 1 and 100")
	}
	if query.Type != "" && query.Type != model.TransactionTypeIncome && query.Type != model.TransactionTypeExpense {
		return model.TransactionPage{}, invalidTransactionInput("transaction type must be income or expense")
	}
	if !query.From.IsZero() && !query.To.IsZero() && query.To.Before(query.From) {
		return model.TransactionPage{}, invalidTransactionInput("to date cannot be before from date")
	}
	if query.Sort != "occurred_at" && query.Sort != "amount" && query.Sort != "created_at" {
		return model.TransactionPage{}, invalidTransactionInput("sort must be occurred_at, amount, or created_at")
	}
	if query.Order != "asc" && query.Order != "desc" {
		return model.TransactionPage{}, invalidTransactionInput("order must be asc or desc")
	}
	return s.repository.ListTransactions(ctx, userID, query)
}

func (s *TransactionService) GetTransaction(ctx context.Context, userID, transactionID string) (model.Transaction, error) {
	if userID == "" {
		return model.Transaction{}, invalidTransactionInput("user ID is required")
	}
	if transactionID == "" {
		return model.Transaction{}, invalidTransactionInput("transaction ID is required")
	}
	return s.repository.GetTransaction(ctx, userID, transactionID)
}

func (s *TransactionService) UpdateTransaction(ctx context.Context, userID string, transaction model.Transaction) (model.Transaction, error) {
	transaction.UserID = userID
	transaction.Description = strings.TrimSpace(transaction.Description)
	if transaction.ID == "" {
		return model.Transaction{}, invalidTransactionInput("transaction ID is required")
	}
	if userID == "" {
		return model.Transaction{}, invalidTransactionInput("user ID is required")
	}
	if transaction.CategoryID == "" {
		return model.Transaction{}, invalidTransactionInput("category ID is required")
	}
	if transaction.Amount <= 0 {
		return model.Transaction{}, invalidTransactionInput("amount must be greater than zero")
	}
	if transaction.Type != model.TransactionTypeIncome && transaction.Type != model.TransactionTypeExpense {
		return model.Transaction{}, invalidTransactionInput("transaction type must be income or expense")
	}
	if transaction.OccurredAt.IsZero() {
		return model.Transaction{}, invalidTransactionInput("occurred_at is required")
	}
	if _, err := s.categoryRepository.GetCategory(ctx, userID, transaction.CategoryID); err != nil {
		return model.Transaction{}, err
	}
	return s.repository.UpdateTransaction(ctx, userID, transaction)
}

func (s *TransactionService) DeleteTransaction(ctx context.Context, userID, transactionID string) error {
	if userID == "" {
		return invalidTransactionInput("user ID is required")
	}
	if transactionID == "" {
		return invalidTransactionInput("transaction ID is required")
	}
	return s.repository.DeleteTransaction(ctx, userID, transactionID)
}

func invalidTransactionInput(message string) error {
	return fmt.Errorf("%w: %s", model.ErrInvalidInput, message)
}
