package distribution

import (
	"context"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type DistributionRepository interface {
	SaveDistribution(ctx context.Context, input SaveDistributionInput) (SavedDistribution, error)
}

type StockRepository interface {
	ListAvailableStock(ctx context.Context, headquartersID int64) ([]AvailableStockRow, error)
}

type MovementAppender interface {
	Append(ctx context.Context, entries []logistics.MovementEntryInput) error
}

type ThresholdProvider interface {
	ListThresholdSettings(ctx context.Context, headquartersID int64) ([]LowStockThresholdSetting, error)
}

type LowStockNotifier interface {
	NotifyLowStock(ctx context.Context, event LowStockAlertEvent) (LowStockNotificationReport, error)
}

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
