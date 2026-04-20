package platform

import (
	"context"
	"errors"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type stubThresholdService struct {
	settings []reference.ThresholdSetting
	err      error
}

func (s stubThresholdService) ThresholdSettings(_ context.Context, headquartersID int64) ([]reference.ThresholdSetting, error) {
	if s.err != nil {
		return nil, s.err
	}

	return append([]reference.ThresholdSetting(nil), s.settings...), nil
}

func (s stubThresholdService) ReplaceThresholds(_ context.Context, headquartersID int64, rows []reference.SaveThresholdInput) error {
	return nil
}

func TestDistributionThresholdProviderListThresholdSettings(t *testing.T) {
	t.Run("filters categories without configured threshold", func(t *testing.T) {
		threshold := int64(8)
		provider := distributionThresholdProvider{
			thresholds: stubThresholdService{
				settings: []reference.ThresholdSetting{
					{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ThresholdQuantity: &threshold},
					{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottle"},
				},
			},
		}

		rows, err := provider.ListThresholdSettings(context.Background(), 7)
		if err != nil {
			t.Fatalf("ListThresholdSettings() error = %v, want nil", err)
		}
		if len(rows) != 1 {
			t.Fatalf("ListThresholdSettings() rows = %d, want 1", len(rows))
		}
		if rows[0].CategoryID != 10 || rows[0].ThresholdQuantity != 8 {
			t.Fatalf("ListThresholdSettings() row = %+v, want Rice threshold 8", rows[0])
		}
	})

	t.Run("propagates threshold loading error", func(t *testing.T) {
		wantErr := errors.New("boom")
		provider := distributionThresholdProvider{
			thresholds: stubThresholdService{err: wantErr},
		}

		_, err := provider.ListThresholdSettings(context.Background(), 7)
		if !errors.Is(err, wantErr) {
			t.Fatalf("ListThresholdSettings() error = %v, want %v", err, wantErr)
		}
	})
}
