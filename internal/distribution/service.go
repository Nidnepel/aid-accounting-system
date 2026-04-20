package distribution

import (
	"context"
	"fmt"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type Service struct {
	distributions DistributionRepository
	stock         StockRepository
	movements     MovementAppender
	thresholds    ThresholdProvider
	notifier      LowStockNotifier
	now           func() time.Time
	tx            Transactor
}

func NewService(
	distributions DistributionRepository,
	stock StockRepository,
	movements MovementAppender,
	now func() time.Time,
) *Service {
	return &Service{
		distributions: distributions,
		stock:         stock,
		movements:     movements,
		now:           now,
		tx:            noopTransactor{},
	}
}

func NewServiceWithTransactor(
	distributions DistributionRepository,
	stock StockRepository,
	movements MovementAppender,
	now func() time.Time,
	tx Transactor,
) *Service {
	service := NewService(distributions, stock, movements, now)
	if tx != nil {
		service.tx = tx
	}

	return service
}

func NewServiceWithDependencies(
	distributions DistributionRepository,
	stock StockRepository,
	movements MovementAppender,
	now func() time.Time,
	tx Transactor,
	thresholds ThresholdProvider,
	notifier LowStockNotifier,
) *Service {
	service := NewServiceWithTransactor(distributions, stock, movements, now, tx)
	service.thresholds = thresholds
	service.notifier = notifier
	return service
}

func (s *Service) CreateDistribution(ctx context.Context, command CreateDistributionCommand) (CreateDistributionResult, error) {
	if command.ActorUserID <= 0 || command.RegionalHeadquartersID <= 0 || len(command.Lines) == 0 {
		return CreateDistributionResult{}, ErrInvalidDistribution
	}

	availableRows, err := s.stock.ListAvailableStock(ctx, command.RegionalHeadquartersID)
	if err != nil {
		return CreateDistributionResult{}, fmt.Errorf("load available stock: %w", err)
	}

	availableByCategory := make(map[int64]int64, len(availableRows))
	for _, row := range availableRows {
		availableByCategory[row.CategoryID] = row.Quantity
	}

	requestedByCategory := make(map[int64]int64, len(command.Lines))
	saveLines := make([]SaveDistributionLineInput, 0, len(command.Lines))
	movementEntries := make([]logistics.MovementEntryInput, 0, len(command.Lines))
	now := s.now()

	for _, line := range command.Lines {
		if line.CategoryID <= 0 || line.Quantity <= 0 {
			return CreateDistributionResult{}, ErrInvalidDistribution
		}

		requestedByCategory[line.CategoryID] += line.Quantity
		if availableByCategory[line.CategoryID] < requestedByCategory[line.CategoryID] {
			return CreateDistributionResult{}, ErrInsufficientStock
		}

		saveLines = append(saveLines, SaveDistributionLineInput{
			CategoryID: line.CategoryID,
			Quantity:   line.Quantity,
		})
		movementEntries = append(movementEntries, logistics.MovementEntryInput{
			HeadquartersID: command.RegionalHeadquartersID,
			CategoryID:     line.CategoryID,
			ActorUserID:    command.ActorUserID,
			QuantityDelta:  -line.Quantity,
			CreatedAt:      now,
		})
	}

	breachLines, err := s.lowStockBreachLines(ctx, command.RegionalHeadquartersID, availableByCategory, requestedByCategory)
	if err != nil {
		return CreateDistributionResult{}, err
	}

	var result CreateDistributionResult
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		savedDistribution, err := s.distributions.SaveDistribution(txCtx, SaveDistributionInput{
			HeadquartersID: command.RegionalHeadquartersID,
			ActorUserID:    command.ActorUserID,
			CreatedAt:      now,
			Lines:          saveLines,
		})
		if err != nil {
			return fmt.Errorf("save distribution: %w", err)
		}
		if len(savedDistribution.LineIDs) != len(movementEntries) {
			return fmt.Errorf("save distribution: returned %d line ids for %d movement entries", len(savedDistribution.LineIDs), len(movementEntries))
		}

		for idx := range movementEntries {
			lineID := savedDistribution.LineIDs[idx]
			movementEntries[idx].DistributionLineID = &lineID
		}

		if err := s.movements.Append(txCtx, movementEntries); err != nil {
			return fmt.Errorf("append movement entries: %w", err)
		}

		result = CreateDistributionResult{DistributionID: savedDistribution.DistributionID}
		return nil
	})
	if err != nil {
		return CreateDistributionResult{}, err
	}

	if len(breachLines) > 0 {
		result.LowStockTriggered = true
	}
	if len(breachLines) > 0 && s.notifier != nil {
		report, notifyErr := s.notifier.NotifyLowStock(ctx, LowStockAlertEvent{
			HeadquartersID: command.RegionalHeadquartersID,
			TriggeredAt:    now,
			Lines:          breachLines,
		})
		result.NotificationReport = report
		_ = notifyErr
	}

	return result, nil
}

func (s *Service) lowStockBreachLines(
	ctx context.Context,
	headquartersID int64,
	availableByCategory map[int64]int64,
	requestedByCategory map[int64]int64,
) ([]LowStockAlertLine, error) {
	if s.thresholds == nil || len(requestedByCategory) == 0 {
		return nil, nil
	}

	settings, err := s.thresholds.ListThresholdSettings(ctx, headquartersID)
	if err != nil {
		return nil, fmt.Errorf("load low-stock thresholds: %w", err)
	}

	lines := make([]LowStockAlertLine, 0)
	for _, setting := range settings {
		requestedQuantity, ok := requestedByCategory[setting.CategoryID]
		if !ok {
			continue
		}

		currentQuantity := availableByCategory[setting.CategoryID] - requestedQuantity
		if availableByCategory[setting.CategoryID] > setting.ThresholdQuantity && currentQuantity <= setting.ThresholdQuantity {
			lines = append(lines, LowStockAlertLine{
				CategoryID:        setting.CategoryID,
				CategoryName:      setting.CategoryName,
				UnitOfMeasure:     setting.UnitOfMeasure,
				CurrentQuantity:   currentQuantity,
				ThresholdQuantity: setting.ThresholdQuantity,
			})
		}
	}

	return lines, nil
}

type noopTransactor struct{}

func (noopTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
