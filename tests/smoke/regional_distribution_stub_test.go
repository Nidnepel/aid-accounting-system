package smoke

import (
	"context"

	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type noopRegionalStockService struct{}

func (noopRegionalStockService) RegionalStock(_ context.Context, headquartersID int64) ([]inventory.RegionalStockRow, error) {
	return nil, nil
}

type noopRegionalDistributionService struct{}

func (noopRegionalDistributionService) CreateDistribution(_ context.Context, command distribution.CreateDistributionCommand) (distribution.CreateDistributionResult, error) {
	return distribution.CreateDistributionResult{}, nil
}

type noopRegionalThresholdService struct{}

func (noopRegionalThresholdService) ThresholdSettings(_ context.Context, headquartersID int64) ([]reference.ThresholdSetting, error) {
	return nil, nil
}

func (noopRegionalThresholdService) ReplaceThresholds(_ context.Context, headquartersID int64, rows []reference.SaveThresholdInput) error {
	return nil
}
