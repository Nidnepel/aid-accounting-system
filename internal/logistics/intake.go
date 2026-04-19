package logistics

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidIntake = errors.New("invalid intake command")
)

type Category struct {
	ID            int64
	Name          string
	UnitOfMeasure string
}

type RegisterIntakeLine struct {
	CategoryID int64
	Quantity   int64
}

type RegisterIntakeCommand struct {
	ActorUserID           int64
	CentralHeadquartersID int64
	Lines                 []RegisterIntakeLine
}

type RegisterIntakeResult struct {
	IntakeID int64
}

type SaveIntakeLineInput struct {
	CategoryID int64
	Quantity   int64
}

type SaveIntakeInput struct {
	HeadquartersID int64
	ActorUserID    int64
	CreatedAt      time.Time
	Lines          []SaveIntakeLineInput
}

type SavedIntake struct {
	IntakeID int64
	LineIDs  []int64
}

type MovementEntryInput struct {
	HeadquartersID          int64
	CategoryID              int64
	ActorUserID             int64
	QuantityDelta           int64
	IntakeLineID            *int64
	ShipmentLineID          *int64
	ShipmentReceptionLineID *int64
	DistributionLineID      *int64
	CreatedAt               time.Time
}

type IntakeRepository interface {
	SaveIntake(ctx context.Context, input SaveIntakeInput) (SavedIntake, error)
}

type CategoryRepository interface {
	FindByID(ctx context.Context, id int64) (Category, error)
}

type MovementRepository interface {
	Append(ctx context.Context, entries []MovementEntryInput) error
}

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	intakes    IntakeRepository
	categories CategoryRepository
	movements  MovementRepository
	now        func() time.Time
	tx         Transactor
}

func NewService(intakes IntakeRepository, categories CategoryRepository, movements MovementRepository, now func() time.Time) *Service {
	return &Service{
		intakes:    intakes,
		categories: categories,
		movements:  movements,
		now:        now,
		tx:         noopTransactor{},
	}
}

func NewServiceWithTransactor(
	intakes IntakeRepository,
	categories CategoryRepository,
	movements MovementRepository,
	now func() time.Time,
	tx Transactor,
) *Service {
	service := NewService(intakes, categories, movements, now)
	if tx != nil {
		service.tx = tx
	}

	return service
}

func (s *Service) RegisterIntake(ctx context.Context, command RegisterIntakeCommand) (RegisterIntakeResult, error) {
	if command.ActorUserID <= 0 || command.CentralHeadquartersID <= 0 || len(command.Lines) == 0 {
		return RegisterIntakeResult{}, ErrInvalidIntake
	}

	now := s.now()
	saveLines := make([]SaveIntakeLineInput, 0, len(command.Lines))
	movementEntries := make([]MovementEntryInput, 0, len(command.Lines))

	for _, line := range command.Lines {
		if line.CategoryID <= 0 || line.Quantity <= 0 {
			return RegisterIntakeResult{}, ErrInvalidIntake
		}

		if _, err := s.categories.FindByID(ctx, line.CategoryID); err != nil {
			return RegisterIntakeResult{}, fmt.Errorf("load category %d: %w", line.CategoryID, err)
		}

		saveLines = append(saveLines, SaveIntakeLineInput{
			CategoryID: line.CategoryID,
			Quantity:   line.Quantity,
		})
		movementEntries = append(movementEntries, MovementEntryInput{
			HeadquartersID: command.CentralHeadquartersID,
			CategoryID:     line.CategoryID,
			ActorUserID:    command.ActorUserID,
			QuantityDelta:  line.Quantity,
			CreatedAt:      now,
		})
	}

	var result RegisterIntakeResult
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		savedIntake, err := s.intakes.SaveIntake(txCtx, SaveIntakeInput{
			HeadquartersID: command.CentralHeadquartersID,
			ActorUserID:    command.ActorUserID,
			CreatedAt:      now,
			Lines:          saveLines,
		})
		if err != nil {
			return fmt.Errorf("save intake: %w", err)
		}

		if len(savedIntake.LineIDs) != len(movementEntries) {
			return fmt.Errorf("save intake: returned %d line ids for %d movement entries", len(savedIntake.LineIDs), len(movementEntries))
		}

		for idx := range movementEntries {
			lineID := savedIntake.LineIDs[idx]
			movementEntries[idx].IntakeLineID = &lineID
		}

		if err := s.movements.Append(txCtx, movementEntries); err != nil {
			return fmt.Errorf("append movement entries: %w", err)
		}

		result = RegisterIntakeResult{IntakeID: savedIntake.IntakeID}
		return nil
	})
	if err != nil {
		return RegisterIntakeResult{}, err
	}

	return result, nil
}

type noopTransactor struct{}

func (noopTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
