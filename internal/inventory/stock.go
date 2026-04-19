package inventory

import (
	"context"
	"errors"
)

var ErrInvalidHeadquarters = errors.New("invalid headquarters id")

type CentralStockRow struct {
	CategoryID    int64
	CategoryName  string
	UnitOfMeasure string
	Quantity      int64
}

type LedgerRepository interface {
	ListCentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error)
}

type Service struct {
	ledger LedgerRepository
}

func NewService(ledger LedgerRepository) *Service {
	return &Service{ledger: ledger}
}

func (s *Service) CentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error) {
	if headquartersID <= 0 {
		return nil, ErrInvalidHeadquarters
	}

	return s.ledger.ListCentralStock(ctx, headquartersID)
}
