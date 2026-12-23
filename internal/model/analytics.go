package model

type FinancialSummary struct {
	TotalIncome   float64
	TotalExpenses float64
	Balance       float64
}

type CategorySpending struct {
	CategoryID   string
	CategoryName string
	Total        float64
}
