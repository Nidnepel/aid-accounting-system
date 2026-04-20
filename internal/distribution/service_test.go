package distribution

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type fakeStockRepository struct {
	rows            []AvailableStockRow
	err             error
	headquartersIDs []int64
}

func (f *fakeStockRepository) ListAvailableStock(_ context.Context, headquartersID int64) ([]AvailableStockRow, error) {
	f.headquartersIDs = append(f.headquartersIDs, headquartersID)
	if f.err != nil {
		return nil, f.err
	}

	return append([]AvailableStockRow(nil), f.rows...), nil
}

type fakeDistributionRepository struct {
	savedInput SaveDistributionInput
	returned   SavedDistribution
	err        error
}

func (f *fakeDistributionRepository) SaveDistribution(_ context.Context, input SaveDistributionInput) (SavedDistribution, error) {
	if f.err != nil {
		return SavedDistribution{}, f.err
	}

	f.savedInput = input
	return f.returned, nil
}

type fakeMovementAppender struct {
	savedEntries []logistics.MovementEntryInput
	err          error
}

func (f *fakeMovementAppender) Append(_ context.Context, entries []logistics.MovementEntryInput) error {
	if f.err != nil {
		return f.err
	}

	f.savedEntries = append([]logistics.MovementEntryInput(nil), entries...)
	return nil
}

type fakeThresholdProvider struct {
	settings        []LowStockThresholdSetting
	err             error
	headquartersIDs []int64
}

func (f *fakeThresholdProvider) ListThresholdSettings(_ context.Context, headquartersID int64) ([]LowStockThresholdSetting, error) {
	f.headquartersIDs = append(f.headquartersIDs, headquartersID)
	if f.err != nil {
		return nil, f.err
	}

	return append([]LowStockThresholdSetting(nil), f.settings...), nil
}

type fakeLowStockNotifier struct {
	event  LowStockAlertEvent
	report LowStockNotificationReport
	err    error
	calls  int
}

func (f *fakeLowStockNotifier) NotifyLowStock(_ context.Context, event LowStockAlertEvent) (LowStockNotificationReport, error) {
	f.calls++
	f.event = event
	return f.report, f.err
}

type deps struct {
	distributions *fakeDistributionRepository
	stock         *fakeStockRepository
	movements     *fakeMovementAppender
	thresholds    *fakeThresholdProvider
	notifier      *fakeLowStockNotifier
	now           time.Time
}

func newDeps() *deps {
	return &deps{
		distributions: &fakeDistributionRepository{},
		stock:         &fakeStockRepository{},
		movements:     &fakeMovementAppender{},
		thresholds:    &fakeThresholdProvider{},
		notifier:      &fakeLowStockNotifier{},
		now:           time.Date(2026, time.April, 20, 9, 30, 0, 0, time.UTC),
	}
}

func newSUT(d *deps) *Service {
	return NewService(
		d.distributions,
		d.stock,
		d.movements,
		func() time.Time { return d.now },
	)
}

func newSUTWithAlertDeps(d *deps) *Service {
	return NewServiceWithDependencies(
		d.distributions,
		d.stock,
		d.movements,
		func() time.Time { return d.now },
		noopTransactor{},
		d.thresholds,
		d.notifier,
	)
}

func TestServiceCreateDistributionPersistsDocumentAndAppendsLineLinkedStockDecrease(t *testing.T) {
	d := newDeps()
	d.stock.rows = []AvailableStockRow{
		{CategoryID: 10, Quantity: 30},
		{CategoryID: 11, Quantity: 12},
	}
	d.distributions.returned = SavedDistribution{
		DistributionID: 501,
		LineIDs:        []int64{2001, 2002},
	}

	sut := newSUT(d)

	result, err := sut.CreateDistribution(context.Background(), CreateDistributionCommand{
		ActorUserID:            22,
		RegionalHeadquartersID: 7,
		Lines: []CreateDistributionLine{
			{CategoryID: 10, Quantity: 25},
			{CategoryID: 11, Quantity: 8},
		},
	})

	require.NoError(t, err)
	require.Equal(t, int64(501), result.DistributionID)
	require.Equal(t, []int64{7}, d.stock.headquartersIDs)
	require.Equal(t, int64(7), d.distributions.savedInput.HeadquartersID)
	require.Equal(t, int64(22), d.distributions.savedInput.ActorUserID)
	require.Len(t, d.distributions.savedInput.Lines, 2)
	require.Len(t, d.movements.savedEntries, 2)
	require.Equal(t, int64(-25), d.movements.savedEntries[0].QuantityDelta)
	require.Equal(t, int64(-8), d.movements.savedEntries[1].QuantityDelta)
	require.NotNil(t, d.movements.savedEntries[0].DistributionLineID)
	require.NotNil(t, d.movements.savedEntries[1].DistributionLineID)
	require.Equal(t, int64(2001), *d.movements.savedEntries[0].DistributionLineID)
	require.Equal(t, int64(2002), *d.movements.savedEntries[1].DistributionLineID)
	require.Nil(t, d.movements.savedEntries[0].IntakeLineID)
	require.Nil(t, d.movements.savedEntries[0].ShipmentLineID)
	require.Nil(t, d.movements.savedEntries[0].ShipmentReceptionLineID)
}

func TestServiceCreateDistributionRejectsInvalidCommands(t *testing.T) {
	testCases := []struct {
		name string
		cmd  CreateDistributionCommand
		mock func(d *deps)
	}{
		{
			name: "missing headquarters scope",
			cmd: CreateDistributionCommand{
				ActorUserID: 22,
				Lines: []CreateDistributionLine{
					{CategoryID: 10, Quantity: 1},
				},
			},
		},
		{
			name: "zero quantity",
			cmd: CreateDistributionCommand{
				ActorUserID:            22,
				RegionalHeadquartersID: 7,
				Lines: []CreateDistributionLine{
					{CategoryID: 10, Quantity: 0},
				},
			},
			mock: func(d *deps) {
				d.stock.rows = []AvailableStockRow{{CategoryID: 10, Quantity: 30}}
			},
		},
		{
			name: "negative quantity",
			cmd: CreateDistributionCommand{
				ActorUserID:            22,
				RegionalHeadquartersID: 7,
				Lines: []CreateDistributionLine{
					{CategoryID: 10, Quantity: -1},
				},
			},
			mock: func(d *deps) {
				d.stock.rows = []AvailableStockRow{{CategoryID: 10, Quantity: 30}}
			},
		},
		{
			name: "missing actor user",
			cmd: CreateDistributionCommand{
				RegionalHeadquartersID: 7,
				Lines: []CreateDistributionLine{
					{CategoryID: 10, Quantity: 1},
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := newDeps()
			if tc.mock != nil {
				tc.mock(d)
			}

			sut := newSUT(d)

			_, err := sut.CreateDistribution(context.Background(), tc.cmd)

			require.ErrorIs(t, err, ErrInvalidDistribution)
			require.Empty(t, d.distributions.savedInput.Lines)
			require.Empty(t, d.movements.savedEntries)
		})
	}
}

func TestServiceCreateDistributionRejectsInsufficientStock(t *testing.T) {
	d := newDeps()
	d.stock.rows = []AvailableStockRow{
		{CategoryID: 10, Quantity: 5},
	}

	sut := newSUT(d)

	_, err := sut.CreateDistribution(context.Background(), CreateDistributionCommand{
		ActorUserID:            22,
		RegionalHeadquartersID: 7,
		Lines: []CreateDistributionLine{
			{CategoryID: 10, Quantity: 3},
			{CategoryID: 10, Quantity: 4},
		},
	})

	require.ErrorIs(t, err, ErrInsufficientStock)
	require.Empty(t, d.distributions.savedInput.Lines)
	require.Empty(t, d.movements.savedEntries)
}

func TestDistributionFlowTypesDoNotPersistRecipientIdentity(t *testing.T) {
	t.Run("command line carries only category and quantity", func(t *testing.T) {
		lineType := reflect.TypeOf(CreateDistributionLine{})
		require.Equal(t, 2, lineType.NumField())
		require.Equal(t, "CategoryID", lineType.Field(0).Name)
		require.Equal(t, "Quantity", lineType.Field(1).Name)
	})

	t.Run("saved distribution input omits recipient identity", func(t *testing.T) {
		inputType := reflect.TypeOf(SaveDistributionInput{})
		fieldNames := make([]string, 0, inputType.NumField())
		for idx := 0; idx < inputType.NumField(); idx++ {
			fieldNames = append(fieldNames, inputType.Field(idx).Name)
		}

		require.Equal(t, []string{"HeadquartersID", "ActorUserID", "CreatedAt", "Lines"}, fieldNames)
	})
}

func TestServiceCreateDistributionTriggersLowStockAlertWhenThresholdIsReached(t *testing.T) {
	d := newDeps()
	d.stock.rows = []AvailableStockRow{{CategoryID: 10, Quantity: 10}}
	d.distributions.returned = SavedDistribution{
		DistributionID: 501,
		LineIDs:        []int64{2001},
	}
	d.thresholds.settings = []LowStockThresholdSetting{
		{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ThresholdQuantity: 6},
	}
	d.notifier.report = LowStockNotificationReport{Delivered: 1}

	sut := newSUTWithAlertDeps(d)

	result, err := sut.CreateDistribution(context.Background(), CreateDistributionCommand{
		ActorUserID:            22,
		RegionalHeadquartersID: 7,
		Lines: []CreateDistributionLine{
			{CategoryID: 10, Quantity: 4},
		},
	})

	require.NoError(t, err)
	require.True(t, result.LowStockTriggered)
	require.Equal(t, LowStockNotificationReport{Delivered: 1}, result.NotificationReport)
	require.Equal(t, []int64{7}, d.thresholds.headquartersIDs)
	require.Equal(t, 1, d.notifier.calls)
	require.Len(t, d.notifier.event.Lines, 1)
	require.Equal(t, int64(6), d.notifier.event.Lines[0].CurrentQuantity)
	require.Equal(t, int64(6), d.notifier.event.Lines[0].ThresholdQuantity)
}

func TestServiceCreateDistributionDoesNotRollbackCommittedResultWhenLowStockNotifierFails(t *testing.T) {
	d := newDeps()
	d.stock.rows = []AvailableStockRow{{CategoryID: 10, Quantity: 10}}
	d.distributions.returned = SavedDistribution{
		DistributionID: 501,
		LineIDs:        []int64{2001},
	}
	d.thresholds.settings = []LowStockThresholdSetting{
		{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ThresholdQuantity: 6},
	}
	d.notifier.report = LowStockNotificationReport{FailedDelivery: 1}
	d.notifier.err = errors.New("vk failed")

	sut := newSUTWithAlertDeps(d)

	result, err := sut.CreateDistribution(context.Background(), CreateDistributionCommand{
		ActorUserID:            22,
		RegionalHeadquartersID: 7,
		Lines: []CreateDistributionLine{
			{CategoryID: 10, Quantity: 4},
		},
	})

	require.NoError(t, err)
	require.Equal(t, int64(501), result.DistributionID)
	require.True(t, result.LowStockTriggered)
	require.Equal(t, LowStockNotificationReport{FailedDelivery: 1}, result.NotificationReport)
	require.Len(t, d.movements.savedEntries, 1)
	require.Equal(t, 1, d.notifier.calls)
}
