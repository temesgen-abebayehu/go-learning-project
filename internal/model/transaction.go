package model

import "time"

type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

type Transaction struct {
	ID          string
	UserID      string
	CategoryID  string
	Type        TransactionType
	Amount      float64
	Description string
	OccurredAt  time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TransactionListQuery struct {
	From       time.Time
	To         time.Time
	CategoryID string
	Type       TransactionType
	Page       int
	PageSize   int
	Sort       string
	Order      string
}

type TransactionPage struct {
	Transactions []Transaction
	Page         int
	PageSize     int
	Total        int
	TotalPages   int
}
