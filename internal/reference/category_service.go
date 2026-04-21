package reference

import (
	"context"
	"strings"
)

type CategoryService struct {
	store CategoryStore
}

func NewCategoryService(store CategoryStore) *CategoryService {
	return &CategoryService{store: store}
}

func (s *CategoryService) ListCategories(ctx context.Context) ([]Category, error) {
	return s.store.ListCategories(ctx)
}

func (s *CategoryService) GetCategory(ctx context.Context, id int64) (Category, error) {
	if id <= 0 {
		return Category{}, ErrCategoryNotFound
	}

	return s.store.GetCategory(ctx, id)
}

func (s *CategoryService) CreateCategory(ctx context.Context, input CreateCategoryInput) (Category, error) {
	name := strings.TrimSpace(input.Name)
	unitOfMeasure := strings.TrimSpace(input.UnitOfMeasure)
	if name == "" || unitOfMeasure == "" {
		return Category{}, ErrInvalidCategory
	}

	return s.store.CreateCategory(ctx, name, unitOfMeasure)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, input UpdateCategoryInput) (Category, error) {
	name := strings.TrimSpace(input.Name)
	if input.ID <= 0 || name == "" {
		return Category{}, ErrInvalidCategory
	}

	return s.store.UpdateCategoryName(ctx, input.ID, name)
}
