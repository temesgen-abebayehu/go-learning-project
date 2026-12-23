package service

import (
	"context"
	"fmt"
	"time"

	"practice/internal/model"
)

type AnalyticsService struct {
	repository model.IAnalyticsRepository
}

func NewAnalyticsService(repository model.IAnalyticsRepository) model.IAnalyticsService {
	return &AnalyticsService{repository: repository}
}

func (s *AnalyticsService) GetFinancialSummary(ctx context.Context, userID string, from, to time.Time) (model.FinancialSummary, error) {
	if userID == "" {
		return model.FinancialSummary{}, invalidAnalyticsInput("user ID is required")
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return model.FinancialSummary{}, invalidAnalyticsInput("to date cannot be before from date")
	}
	return s.repository.GetFinancialSummary(ctx, userID, from, to)
}

func (s *AnalyticsService) GetCategorySpending(ctx context.Context, userID string, from, to time.Time) ([]model.CategorySpending, error) {
	if userID == "" {
		return nil, invalidAnalyticsInput("user ID is required")
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return nil, invalidAnalyticsInput("to date cannot be before from date")
	}
	return s.repository.GetCategorySpending(ctx, userID, from, to)
}

func invalidAnalyticsInput(message string) error {
	return fmt.Errorf("%w: %s", model.ErrInvalidInput, message)
}
