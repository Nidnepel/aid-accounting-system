package logistics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidShipment      = errors.New("invalid shipment command")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrInvalidShipmentScope = errors.New("invalid shipment scope")
)

const (
	ShipmentStatusPending  = "pending"
	ShipmentStatusReceived = "received"
)

type AvailableStockRow struct {
	CategoryID int64
	Quantity   int64
}

type CreateShipmentLine struct {
	CategoryID int64
	Quantity   int64
}

type CreateShipmentCommand struct {
	ActorUserID               int64
	OriginHeadquartersID      int64
	DestinationHeadquartersID int64
	Lines                     []CreateShipmentLine
}

type CreateShipmentResult struct {
	ShipmentID int64
}

type SaveShipmentLineInput struct {
	CategoryID int64
	Quantity   int64
}

type SaveShipmentInput struct {
	OriginHeadquartersID      int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	Status                    string
	CreatedAt                 time.Time
	Lines                     []SaveShipmentLineInput
}

type SavedShipment struct {
	ShipmentID int64
	LineIDs    []int64
}

type PendingShipment struct {
	ID                          int64
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	Status                      string
	TotalLines                  int
	CreatedAt                   time.Time
}

type ShipmentDetailLine struct {
	CategoryID    int64
	CategoryName  string
	UnitOfMeasure string
	Quantity      int64
}

type ShipmentDetail struct {
	ID                          int64
	OriginHeadquartersID        int64
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	Status                      string
	CreatedAt                   time.Time
	Lines                       []ShipmentDetailLine
}

type ShipmentRepository interface {
	SaveShipment(ctx context.Context, input SaveShipmentInput) (SavedShipment, error)
	ListPendingShipments(ctx context.Context, originHeadquartersID int64) ([]PendingShipment, error)
	FindShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (ShipmentDetail, error)
}

type ShipmentStockRepository interface {
	ListAvailableStock(ctx context.Context, headquartersID int64) ([]AvailableStockRow, error)
}

type ShipmentService struct {
	shipments ShipmentRepository
	stock     ShipmentStockRepository
	movements MovementRepository
	now       func() time.Time
	tx        Transactor
}

func NewShipmentService(
	shipments ShipmentRepository,
	stock ShipmentStockRepository,
	movements MovementRepository,
	now func() time.Time,
) *ShipmentService {
	return &ShipmentService{
		shipments: shipments,
		stock:     stock,
		movements: movements,
		now:       now,
		tx:        noopTransactor{},
	}
}

func NewShipmentServiceWithTransactor(
	shipments ShipmentRepository,
	stock ShipmentStockRepository,
	movements MovementRepository,
	now func() time.Time,
	tx Transactor,
) *ShipmentService {
	service := NewShipmentService(shipments, stock, movements, now)
	if tx != nil {
		service.tx = tx
	}

	return service
}

func (s *ShipmentService) CreateShipment(ctx context.Context, command CreateShipmentCommand) (CreateShipmentResult, error) {
	if command.ActorUserID <= 0 || command.OriginHeadquartersID <= 0 || command.DestinationHeadquartersID <= 0 || len(command.Lines) == 0 {
		return CreateShipmentResult{}, ErrInvalidShipment
	}
	if command.OriginHeadquartersID == command.DestinationHeadquartersID {
		return CreateShipmentResult{}, ErrInvalidShipmentScope
	}

	availableRows, err := s.stock.ListAvailableStock(ctx, command.OriginHeadquartersID)
	if err != nil {
		return CreateShipmentResult{}, fmt.Errorf("load available stock: %w", err)
	}

	availableByCategory := make(map[int64]int64, len(availableRows))
	for _, row := range availableRows {
		availableByCategory[row.CategoryID] = row.Quantity
	}

	requestedByCategory := make(map[int64]int64, len(command.Lines))
	saveLines := make([]SaveShipmentLineInput, 0, len(command.Lines))
	movementEntries := make([]MovementEntryInput, 0, len(command.Lines))
	now := s.now()

	for _, line := range command.Lines {
		if line.CategoryID <= 0 || line.Quantity <= 0 {
			return CreateShipmentResult{}, ErrInvalidShipment
		}

		requestedByCategory[line.CategoryID] += line.Quantity
		if availableByCategory[line.CategoryID] < requestedByCategory[line.CategoryID] {
			return CreateShipmentResult{}, ErrInsufficientStock
		}

		saveLines = append(saveLines, SaveShipmentLineInput{
			CategoryID: line.CategoryID,
			Quantity:   line.Quantity,
		})
		movementEntries = append(movementEntries, MovementEntryInput{
			HeadquartersID: command.OriginHeadquartersID,
			CategoryID:     line.CategoryID,
			ActorUserID:    command.ActorUserID,
			QuantityDelta:  -line.Quantity,
			CreatedAt:      now,
		})
	}

	var result CreateShipmentResult
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		savedShipment, err := s.shipments.SaveShipment(txCtx, SaveShipmentInput{
			OriginHeadquartersID:      command.OriginHeadquartersID,
			DestinationHeadquartersID: command.DestinationHeadquartersID,
			ActorUserID:               command.ActorUserID,
			Status:                    ShipmentStatusPending,
			CreatedAt:                 now,
			Lines:                     saveLines,
		})
		if err != nil {
			return fmt.Errorf("save shipment: %w", err)
		}

		if len(savedShipment.LineIDs) != len(movementEntries) {
			return fmt.Errorf("save shipment: returned %d line ids for %d movement entries", len(savedShipment.LineIDs), len(movementEntries))
		}

		for idx := range movementEntries {
			lineID := savedShipment.LineIDs[idx]
			movementEntries[idx].ShipmentLineID = &lineID
		}

		if err := s.movements.Append(txCtx, movementEntries); err != nil {
			return fmt.Errorf("append movement entries: %w", err)
		}

		result = CreateShipmentResult{ShipmentID: savedShipment.ShipmentID}
		return nil
	})
	if err != nil {
		return CreateShipmentResult{}, err
	}

	return result, nil
}

func (s *ShipmentService) PendingShipments(ctx context.Context, originHeadquartersID int64) ([]PendingShipment, error) {
	if originHeadquartersID <= 0 {
		return nil, ErrInvalidShipmentScope
	}

	return s.shipments.ListPendingShipments(ctx, originHeadquartersID)
}

func (s *ShipmentService) ShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (ShipmentDetail, error) {
	if shipmentID <= 0 || originHeadquartersID <= 0 {
		return ShipmentDetail{}, ErrInvalidShipmentScope
	}

	detail, err := s.shipments.FindShipmentDetail(ctx, shipmentID, originHeadquartersID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ShipmentDetail{}, err
		}
		return ShipmentDetail{}, fmt.Errorf("load shipment detail: %w", err)
	}

	return detail, nil
}
