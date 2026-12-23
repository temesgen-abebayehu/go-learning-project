package service

import (
	"context"
	"fmt"
	"strings"

	"practice/internal/model"
)

type CategoryService struct {
	repository model.ICategoryRepository
}

func NewCategoryService(repository model.ICategoryRepository) model.ICategoryService {
	return &CategoryService{repository: repository}
}

func (s *CategoryService) CreateCategory(ctx context.Context, userID string, category model.Category) (model.Category, error) {
	category.UserID = userID
	category.Name = strings.TrimSpace(category.Name)
	if category.UserID == "" {
		return model.Category{}, invalidCategoryInput("user ID is required")
	}
	if category.Name == "" {
		return model.Category{}, invalidCategoryInput("category name is required")
	}
	return s.repository.CreateCategory(ctx, category)
}

func (s *CategoryService) ListCategories(ctx context.Context, userID string) ([]model.Category, error) {
	if userID == "" {
		return nil, invalidCategoryInput("user ID is required")
	}
	return s.repository.ListCategories(ctx, userID)
}

func (s *CategoryService) GetCategory(ctx context.Context, userID, categoryID string) (model.Category, error) {
	if userID == "" {
		return model.Category{}, invalidCategoryInput("user ID is required")
	}
	if categoryID == "" {
		return model.Category{}, invalidCategoryInput("category ID is required")
	}
	return s.repository.GetCategory(ctx, userID, categoryID)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, userID string, category model.Category) (model.Category, error) {
	category.UserID = userID
	category.Name = strings.TrimSpace(category.Name)
	if category.UserID == "" {
		return model.Category{}, invalidCategoryInput("user ID is required")
	}
	if category.ID == "" {
		return model.Category{}, invalidCategoryInput("category ID is required")
	}
	if category.Name == "" {
		return model.Category{}, invalidCategoryInput("category name is required")
	}
	return s.repository.UpdateCategory(ctx, userID, category)
}

func (s *CategoryService) DeleteCategory(ctx context.Context, userID, categoryID string) error {
	if userID == "" {
		return invalidCategoryInput("user ID is required")
	}
	if categoryID == "" {
		return invalidCategoryInput("category ID is required")
	}
	return s.repository.DeleteCategory(ctx, userID, categoryID)
}

func invalidCategoryInput(message string) error {
	return fmt.Errorf("%w: %s", model.ErrInvalidInput, message)
}
