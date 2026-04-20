package reference

import "context"

type ThresholdSetting struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	ThresholdQuantity *int64
}

type SaveThresholdInput struct {
	CategoryID int64
	Quantity   *int64
}

type ThresholdService interface {
	ThresholdSettings(ctx context.Context, headquartersID int64) ([]ThresholdSetting, error)
	ReplaceThresholds(ctx context.Context, headquartersID int64, rows []SaveThresholdInput) error
}
