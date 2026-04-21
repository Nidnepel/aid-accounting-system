package reference

import (
	"context"
	"strings"
)

type HeadquartersService struct {
	store HeadquartersStore
}

func NewHeadquartersService(store HeadquartersStore) *HeadquartersService {
	return &HeadquartersService{store: store}
}

func (s *HeadquartersService) ListHeadquarters(ctx context.Context) ([]Headquarters, error) {
	return s.store.ListHeadquarters(ctx)
}

func (s *HeadquartersService) ListRegionalHeadquarters(ctx context.Context) ([]Headquarters, error) {
	return s.store.ListRegionalHeadquarters(ctx)
}

func (s *HeadquartersService) GetHeadquarters(ctx context.Context, id int64) (Headquarters, error) {
	if id <= 0 {
		return Headquarters{}, ErrHeadquartersNotFound
	}

	return s.store.GetHeadquarters(ctx, id)
}

func (s *HeadquartersService) CreateHeadquarters(ctx context.Context, input CreateHeadquartersInput) (Headquarters, error) {
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)
	if name == "" || code == "" {
		return Headquarters{}, ErrInvalidHeadquarters
	}

	return s.store.CreateRegionalHeadquarters(ctx, name, code)
}

func (s *HeadquartersService) UpdateHeadquarters(ctx context.Context, input UpdateHeadquartersInput) (Headquarters, error) {
	name := strings.TrimSpace(input.Name)
	code := strings.TrimSpace(input.Code)
	if input.ID <= 0 || name == "" || code == "" {
		return Headquarters{}, ErrInvalidHeadquarters
	}

	return s.store.UpdateHeadquarters(ctx, input.ID, name, code)
}
