package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"practice/internal/constant/model/db"
	"practice/internal/model"
)

type AnalyticsRepository struct {
	queries *db.Queries
}

func NewAnalyticsRepository(queries *db.Queries) model.IAnalyticsRepository {
	return &AnalyticsRepository{queries: queries}
}

func (s *AnalyticsRepository) GetFinancialSummary(ctx context.Context, userID string, from, to time.Time) (model.FinancialSummary, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.FinancialSummary{}, err
	}
	result, err := s.queries.GetFinancialSummary(ctx, db.GetFinancialSummaryParams{
		UserID:   parsedUserID,
		FromDate: pgtype.Timestamptz{Time: from, Valid: !from.IsZero()},
		ToDate:   pgtype.Timestamptz{Time: to, Valid: !to.IsZero()},
	})
	if err != nil {
		return model.FinancialSummary{}, err
	}
	return model.FinancialSummary{
		TotalIncome:   result.TotalIncome,
		TotalExpenses: result.TotalExpenses,
		Balance:       result.Balance,
	}, nil
}

func (s *AnalyticsRepository) GetCategorySpending(ctx context.Context, userID string, from, to time.Time) ([]model.CategorySpending, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.GetCategorySpending(ctx, db.GetCategorySpendingParams{
		UserID:   parsedUserID,
		FromDate: pgtype.Timestamptz{Time: from, Valid: !from.IsZero()},
		ToDate:   pgtype.Timestamptz{Time: to, Valid: !to.IsZero()},
	})
	if err != nil {
		return nil, err
	}
	spending := make([]model.CategorySpending, 0, len(rows))
	for _, row := range rows {
		spending = append(spending, model.CategorySpending{
			CategoryID:   row.CategoryID,
			CategoryName: row.CategoryName,
			Total:        row.Total,
		})
	}
	return spending, nil
}
