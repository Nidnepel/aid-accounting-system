package platform

import (
	"context"

	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type distributionThresholdProvider struct {
	thresholds reference.ThresholdService
}

func (p distributionThresholdProvider) ListThresholdSettings(ctx context.Context, headquartersID int64) ([]distribution.LowStockThresholdSetting, error) {
	settings, err := p.thresholds.ThresholdSettings(ctx, headquartersID)
	if err != nil {
		return nil, err
	}

	rows := make([]distribution.LowStockThresholdSetting, 0, len(settings))
	for _, setting := range settings {
		if setting.ThresholdQuantity == nil {
			continue
		}
		rows = append(rows, distribution.LowStockThresholdSetting{
			CategoryID:        setting.CategoryID,
			CategoryName:      setting.CategoryName,
			UnitOfMeasure:     setting.UnitOfMeasure,
			ThresholdQuantity: *setting.ThresholdQuantity,
		})
	}

	return rows, nil
}
