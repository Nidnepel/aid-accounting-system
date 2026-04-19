package logistics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidShipmentReception = errors.New("invalid shipment reception command")
	ErrShipmentAlreadyReceived  = errors.New("shipment already received")
)

type InboundPendingShipment struct {
	ID                     int64
	OriginHeadquartersID   int64
	OriginHeadquartersName string
	Status                 string
	TotalLines             int
	CreatedAt              time.Time
}

type InboundShipmentLine struct {
	ShipmentLineID   int64
	CategoryID       int64
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   *int64
}

type InboundShipmentDetail struct {
	ID                        int64
	OriginHeadquartersID      int64
	OriginHeadquartersName    string
	DestinationHeadquartersID int64
	Status                    string
	CreatedAt                 time.Time
	Lines                     []InboundShipmentLine
	HasDiscrepancy            bool
}

type ReceiveShipmentLine struct {
	ShipmentLineID int64
	ActualQuantity int64
}

type ReceiveShipmentCommand struct {
	ShipmentID                int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	Lines                     []ReceiveShipmentLine
}

type SaveShipmentReceptionLineInput struct {
	ShipmentLineID int64
	ActualQuantity int64
}

type SaveShipmentReceptionInput struct {
	ShipmentID                int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	CreatedAt                 time.Time
	Lines                     []SaveShipmentReceptionLineInput
}

type SavedShipmentReception struct {
	ReceptionID int64
	LineIDs     []int64
}

type DiscrepancyNotificationReport struct {
	Delivered             int
	SkippedMissingBinding int
	FailedDelivery        int
}

type ShipmentDiscrepancyLine struct {
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   int64
}

type ShipmentDiscrepancyEvent struct {
	ShipmentID                  int64
	OriginHeadquartersID        int64
	OriginHeadquartersName      string
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	ReceivedAt                  time.Time
	Lines                       []ShipmentDiscrepancyLine
}

type ReceiveShipmentResult struct {
	ShipmentID         int64
	ReceptionID        int64
	HasDiscrepancy     bool
	NotificationReport DiscrepancyNotificationReport
}

type InboundShipmentRepository interface {
	ListInboundPendingShipments(ctx context.Context, headquartersID int64) ([]InboundPendingShipment, error)
	FindInboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (InboundShipmentDetail, error)
	FinalizeShipmentReception(ctx context.Context, input SaveShipmentReceptionInput) (SavedShipmentReception, error)
}

type ShipmentDiscrepancyNotifier interface {
	NotifyShipmentDiscrepancy(ctx context.Context, event ShipmentDiscrepancyEvent) (DiscrepancyNotificationReport, error)
}

type ShipmentReceptionService struct {
	shipments InboundShipmentRepository
	movements MovementRepository
	now       func() time.Time
	tx        Transactor
	notifier  ShipmentDiscrepancyNotifier
}

func NewShipmentReceptionService(
	shipments InboundShipmentRepository,
	movements MovementRepository,
	now func() time.Time,
) *ShipmentReceptionService {
	return &ShipmentReceptionService{
		shipments: shipments,
		movements: movements,
		now:       now,
		tx:        noopTransactor{},
	}
}

func NewShipmentReceptionServiceWithDependencies(
	shipments InboundShipmentRepository,
	movements MovementRepository,
	now func() time.Time,
	tx Transactor,
	notifier ShipmentDiscrepancyNotifier,
) *ShipmentReceptionService {
	service := NewShipmentReceptionService(shipments, movements, now)
	if tx != nil {
		service.tx = tx
	}
	service.notifier = notifier

	return service
}

func (s *ShipmentReceptionService) PendingInboundShipments(ctx context.Context, destinationHeadquartersID int64) ([]InboundPendingShipment, error) {
	if destinationHeadquartersID <= 0 {
		return nil, ErrInvalidShipmentScope
	}

	return s.shipments.ListInboundPendingShipments(ctx, destinationHeadquartersID)
}

func (s *ShipmentReceptionService) InboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (InboundShipmentDetail, error) {
	if shipmentID <= 0 || destinationHeadquartersID <= 0 {
		return InboundShipmentDetail{}, ErrInvalidShipmentScope
	}

	detail, err := s.shipments.FindInboundShipmentDetail(ctx, shipmentID, destinationHeadquartersID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundShipmentDetail{}, err
		}
		return InboundShipmentDetail{}, fmt.Errorf("load inbound shipment detail: %w", err)
	}

	return detail, nil
}

func (s *ShipmentReceptionService) ReceiveShipment(ctx context.Context, command ReceiveShipmentCommand) (ReceiveShipmentResult, error) {
	if command.ShipmentID <= 0 || command.DestinationHeadquartersID <= 0 || command.ActorUserID <= 0 || len(command.Lines) == 0 {
		return ReceiveShipmentResult{}, ErrInvalidShipmentReception
	}

	detail, err := s.InboundShipmentDetail(ctx, command.ShipmentID, command.DestinationHeadquartersID)
	if err != nil {
		return ReceiveShipmentResult{}, err
	}
	if detail.Status == ShipmentStatusReceived {
		return ReceiveShipmentResult{}, ErrShipmentAlreadyReceived
	}

	actualByLine := make(map[int64]int64, len(command.Lines))
	for _, line := range command.Lines {
		if line.ShipmentLineID <= 0 || line.ActualQuantity < 0 {
			return ReceiveShipmentResult{}, ErrInvalidShipmentReception
		}
		if _, exists := actualByLine[line.ShipmentLineID]; exists {
			return ReceiveShipmentResult{}, ErrInvalidShipmentReception
		}
		actualByLine[line.ShipmentLineID] = line.ActualQuantity
	}
	if len(actualByLine) != len(detail.Lines) {
		return ReceiveShipmentResult{}, ErrInvalidShipmentReception
	}

	now := s.now()
	saveLines := make([]SaveShipmentReceptionLineInput, 0, len(detail.Lines))
	movementEntries := make([]MovementEntryInput, 0, len(detail.Lines))
	discrepancyLines := make([]ShipmentDiscrepancyLine, 0)
	hasDiscrepancy := false

	for _, line := range detail.Lines {
		actualQuantity, ok := actualByLine[line.ShipmentLineID]
		if !ok || line.ShipmentLineID <= 0 || line.ExpectedQuantity < 0 {
			return ReceiveShipmentResult{}, ErrInvalidShipmentReception
		}
		if actualQuantity > line.ExpectedQuantity {
			return ReceiveShipmentResult{}, ErrInvalidShipmentReception
		}

		saveLines = append(saveLines, SaveShipmentReceptionLineInput{
			ShipmentLineID: line.ShipmentLineID,
			ActualQuantity: actualQuantity,
		})

		if actualQuantity > 0 {
			movementEntries = append(movementEntries, MovementEntryInput{
				HeadquartersID: command.DestinationHeadquartersID,
				CategoryID:     line.CategoryID,
				ActorUserID:    command.ActorUserID,
				QuantityDelta:  actualQuantity,
				CreatedAt:      now,
			})
		}

		if actualQuantity < line.ExpectedQuantity {
			hasDiscrepancy = true
			discrepancyLines = append(discrepancyLines, ShipmentDiscrepancyLine{
				CategoryName:     line.CategoryName,
				UnitOfMeasure:    line.UnitOfMeasure,
				ExpectedQuantity: line.ExpectedQuantity,
				ActualQuantity:   actualQuantity,
			})
		}
	}

	var result ReceiveShipmentResult
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		savedReception, err := s.shipments.FinalizeShipmentReception(txCtx, SaveShipmentReceptionInput{
			ShipmentID:                command.ShipmentID,
			DestinationHeadquartersID: command.DestinationHeadquartersID,
			ActorUserID:               command.ActorUserID,
			CreatedAt:                 now,
			Lines:                     saveLines,
		})
		if err != nil {
			return err
		}
		if len(savedReception.LineIDs) != len(saveLines) {
			return fmt.Errorf("save shipment reception: returned %d line ids for %d reception lines", len(savedReception.LineIDs), len(saveLines))
		}

		for idx, savedLineID := range savedReception.LineIDs {
			if saveLines[idx].ActualQuantity <= 0 {
				continue
			}

			movementIndex := 0
			for _, line := range saveLines[:idx+1] {
				if line.ActualQuantity > 0 {
					movementIndex++
				}
			}
			movementEntries[movementIndex-1].ShipmentReceptionLineID = &savedLineID
		}

		if len(movementEntries) > 0 {
			if err := s.movements.Append(txCtx, movementEntries); err != nil {
				return fmt.Errorf("append shipment reception movement entries: %w", err)
			}
		}

		result = ReceiveShipmentResult{
			ShipmentID:     command.ShipmentID,
			ReceptionID:    savedReception.ReceptionID,
			HasDiscrepancy: hasDiscrepancy,
		}

		return nil
	})
	if err != nil {
		return ReceiveShipmentResult{}, err
	}

	if hasDiscrepancy && s.notifier != nil {
		report, notifyErr := s.notifier.NotifyShipmentDiscrepancy(ctx, ShipmentDiscrepancyEvent{
			ShipmentID:                  detail.ID,
			OriginHeadquartersID:        detail.OriginHeadquartersID,
			OriginHeadquartersName:      detail.OriginHeadquartersName,
			DestinationHeadquartersID:   detail.DestinationHeadquartersID,
			DestinationHeadquartersName: "",
			ReceivedAt:                  now,
			Lines:                       discrepancyLines,
		})
		result.NotificationReport = report
		_ = notifyErr
	}

	return result, nil
}
