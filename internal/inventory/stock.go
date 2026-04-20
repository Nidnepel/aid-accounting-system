package inventory

import (
	"context"
	"errors"

	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

var ErrInvalidHeadquarters = errors.New("invalid headquarters id")

type CentralStockRow struct {
	CategoryID    int64
	CategoryName  string
	UnitOfMeasure string
	Quantity      int64
}

type RegionalStockRow struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	Quantity          int64
	ThresholdQuantity *int64
	LowStockBreached  bool
}

type LedgerRepository interface {
	ListCentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error)
}

type RegionalLedgerRepository interface {
	ListRegionalStock(ctx context.Context, headquartersID int64) ([]RegionalStockRow, error)
}

type Service struct {
	ledger LedgerRepository
}

type RegionalService struct {
	ledger     RegionalLedgerRepository
	thresholds reference.ThresholdService
}

func NewService(ledger LedgerRepository) *Service {
	return &Service{ledger: ledger}
}

func NewRegionalService(ledger RegionalLedgerRepository) *RegionalService {
	return &RegionalService{ledger: ledger}
}

func NewRegionalServiceWithThresholds(ledger RegionalLedgerRepository, thresholds reference.ThresholdService) *RegionalService {
	return &RegionalService{
		ledger:     ledger,
		thresholds: thresholds,
	}
}

func (s *Service) CentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error) {
	if headquartersID <= 0 {
		return nil, ErrInvalidHeadquarters
	}

	return s.ledger.ListCentralStock(ctx, headquartersID)
}

func (s *RegionalService) RegionalStock(ctx context.Context, headquartersID int64) ([]RegionalStockRow, error) {
	if headquartersID <= 0 {
		return nil, ErrInvalidHeadquarters
	}

	rows, err := s.ledger.ListRegionalStock(ctx, headquartersID)
	if err != nil {
		return nil, err
	}
	if s.thresholds == nil {
		return rows, nil
	}

	settings, err := s.thresholds.ThresholdSettings(ctx, headquartersID)
	if err != nil {
		return nil, err
	}

	rowIndexByCategory := make(map[int64]int, len(rows))
	for idx := range rows {
		rowIndexByCategory[rows[idx].CategoryID] = idx
	}

	for _, setting := range settings {
		if setting.ThresholdQuantity == nil {
			continue
		}

		rowIndex, ok := rowIndexByCategory[setting.CategoryID]
		if !ok {
			rows = append(rows, RegionalStockRow{
				CategoryID:        setting.CategoryID,
				CategoryName:      setting.CategoryName,
				UnitOfMeasure:     setting.UnitOfMeasure,
				Quantity:          0,
				ThresholdQuantity: setting.ThresholdQuantity,
				LowStockBreached:  true,
			})
			rowIndexByCategory[setting.CategoryID] = len(rows) - 1
			continue
		}

		rows[rowIndex].ThresholdQuantity = setting.ThresholdQuantity
		rows[rowIndex].LowStockBreached = rows[rowIndex].Quantity <= *setting.ThresholdQuantity
	}

	return rows, nil
}
