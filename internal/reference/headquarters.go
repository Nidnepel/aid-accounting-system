package reference

import (
	"context"
	"errors"
)

type Headquarters struct {
	ID   int64
	Name string
	Code string
	Kind string
}

type HeadquartersRepository interface {
	ListRegionalHeadquarters(ctx context.Context) ([]Headquarters, error)
}

type HeadquartersStore interface {
	HeadquartersRepository
	ListHeadquarters(ctx context.Context) ([]Headquarters, error)
	GetHeadquarters(ctx context.Context, id int64) (Headquarters, error)
	CreateRegionalHeadquarters(ctx context.Context, name, code string) (Headquarters, error)
	UpdateHeadquarters(ctx context.Context, id int64, name, code string) (Headquarters, error)
}

type CreateHeadquartersInput struct {
	Name string
	Code string
}

type UpdateHeadquartersInput struct {
	ID   int64
	Name string
	Code string
}

var (
	ErrInvalidHeadquarters    = errors.New("invalid headquarters")
	ErrHeadquartersNotFound   = errors.New("headquarters not found")
	ErrHeadquartersCodeExists = errors.New("headquarters code already exists")
)
