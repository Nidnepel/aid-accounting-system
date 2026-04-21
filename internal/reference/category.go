package reference

import (
	"context"
	"errors"
)

type Category struct {
	ID            int64
	Name          string
	UnitOfMeasure string
}

type CategoryRepository interface {
	ListCategories(ctx context.Context) ([]Category, error)
}

type CategoryStore interface {
	CategoryRepository
	GetCategory(ctx context.Context, id int64) (Category, error)
	CreateCategory(ctx context.Context, name, unitOfMeasure string) (Category, error)
	UpdateCategoryName(ctx context.Context, id int64, name string) (Category, error)
}

type CreateCategoryInput struct {
	Name          string
	UnitOfMeasure string
}

type UpdateCategoryInput struct {
	ID   int64
	Name string
}

var (
	ErrInvalidCategory    = errors.New("invalid category")
	ErrCategoryNotFound   = errors.New("category not found")
	ErrCategoryNameExists = errors.New("category name already exists")
)
