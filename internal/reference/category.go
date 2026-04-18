package reference

import "context"

type Category struct {
	ID            int64
	Name          string
	UnitOfMeasure string
}

type CategoryRepository interface {
	ListCategories(ctx context.Context) ([]Category, error)
}
