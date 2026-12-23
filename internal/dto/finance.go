package dto

import (
	"time"

	"practice/internal/model"
)

type CategoryRequest struct {
	Name string `json:"name"`
}

type CategoryResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TransactionRequest struct {
	CategoryID  string                `json:"category_id"`
	Type        model.TransactionType `json:"type"`
	Amount      float64               `json:"amount"`
	Description string                `json:"description"`
	OccurredAt  time.Time             `json:"occurred_at"`
}

type TransactionResponse struct {
	ID          string                `json:"id"`
	CategoryID  string                `json:"category_id"`
	Type        model.TransactionType `json:"type"`
	Amount      float64               `json:"amount"`
	Description string                `json:"description"`
	OccurredAt  time.Time             `json:"occurred_at"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
}

type TransactionPageResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Page         int                   `json:"page"`
	PageSize     int                   `json:"page_size"`
	Total        int                   `json:"total"`
	TotalPages   int                   `json:"total_pages"`
}

type FinancialSummaryResponse struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	Balance       float64 `json:"balance"`
}

type CategorySpendingResponse struct {
	CategoryID   string  `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Total        float64 `json:"total"`
}

func NewCategoryResponse(category model.Category) CategoryResponse {
	return CategoryResponse{
		ID:        category.ID,
		Name:      category.Name,
		CreatedAt: category.CreatedAt,
		UpdatedAt: category.UpdatedAt,
	}
}

func NewTransactionResponse(transaction model.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:          transaction.ID,
		CategoryID:  transaction.CategoryID,
		Type:        transaction.Type,
		Amount:      transaction.Amount,
		Description: transaction.Description,
		OccurredAt:  transaction.OccurredAt,
		CreatedAt:   transaction.CreatedAt,
		UpdatedAt:   transaction.UpdatedAt,
	}
}

func NewTransactionPageResponse(page model.TransactionPage) TransactionPageResponse {
	transactions := make([]TransactionResponse, 0, len(page.Transactions))
	for _, transaction := range page.Transactions {
		transactions = append(transactions, NewTransactionResponse(transaction))
	}
	return TransactionPageResponse{
		Transactions: transactions,
		Page:         page.Page,
		PageSize:     page.PageSize,
		Total:        page.Total,
		TotalPages:   page.TotalPages,
	}
}

func NewFinancialSummaryResponse(summary model.FinancialSummary) FinancialSummaryResponse {
	return FinancialSummaryResponse{
		TotalIncome:   summary.TotalIncome,
		TotalExpenses: summary.TotalExpenses,
		Balance:       summary.Balance,
	}
}

func NewCategorySpendingResponses(spending []model.CategorySpending) []CategorySpendingResponse {
	responses := make([]CategorySpendingResponse, 0, len(spending))
	for _, item := range spending {
		responses = append(responses, CategorySpendingResponse{
			CategoryID:   item.CategoryID,
			CategoryName: item.CategoryName,
			Total:        item.Total,
		})
	}
	return responses
}

func (r CategoryRequest) ToModel() model.Category {
	return model.Category{Name: r.Name}
}

func (r TransactionRequest) ToModel() model.Transaction {
	return model.Transaction{
		CategoryID:  r.CategoryID,
		Type:        r.Type,
		Amount:      r.Amount,
		Description: r.Description,
		OccurredAt:  r.OccurredAt,
	}
}
