package logistics

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

type fakeInboundShipmentRepository struct {
	detail        InboundShipmentDetail
	detailErr     error
	finalizeInput SaveShipmentReceptionInput
	finalize      SavedShipmentReception
	finalizeErr   error
}

type fakeDiscrepancyNotifier struct {
	event  ShipmentDiscrepancyEvent
	report DiscrepancyNotificationReport
	err    error
	calls  int
}

func (f *fakeInboundShipmentRepository) ListInboundPendingShipments(_ context.Context, headquartersID int64) ([]InboundPendingShipment, error) {
	return nil, nil
}

func (f *fakeInboundShipmentRepository) FindInboundShipmentDetail(_ context.Context, shipmentID, destinationHeadquartersID int64) (InboundShipmentDetail, error) {
	if f.detailErr != nil {
		return InboundShipmentDetail{}, f.detailErr
	}

	return f.detail, nil
}

func (f *fakeInboundShipmentRepository) FinalizeShipmentReception(_ context.Context, input SaveShipmentReceptionInput) (SavedShipmentReception, error) {
	if f.finalizeErr != nil {
		return SavedShipmentReception{}, f.finalizeErr
	}

	f.finalizeInput = input
	return f.finalize, nil
}

func (f *fakeDiscrepancyNotifier) NotifyShipmentDiscrepancy(_ context.Context, event ShipmentDiscrepancyEvent) (DiscrepancyNotificationReport, error) {
	f.calls++
	f.event = event
	return f.report, f.err
}

func TestShipmentReceptionServiceReceiveShipmentPersistsReceptionAndAppendsRegionalStockByActualQuantity(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{
		detail: InboundShipmentDetail{
			ID:                        501,
			OriginHeadquartersID:      1,
			OriginHeadquartersName:    "Центральный штаб",
			DestinationHeadquartersID: 7,
			Status:                    ShipmentStatusPending,
			Lines: []InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25},
				{ShipmentLineID: 1002, CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottle", ExpectedQuantity: 8},
			},
		},
		finalize: SavedShipmentReception{
			ReceptionID: 901,
			LineIDs:     []int64{2001, 2002},
		},
	}
	movements := &fakeMovementRepository{}
	service := NewShipmentReceptionService(receptions, movements, time.Now)

	result, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 25},
			{ShipmentLineID: 1002, ActualQuantity: 5},
		},
	})
	if err != nil {
		t.Fatalf("ReceiveShipment() error = %v, want nil", err)
	}

	if !result.HasDiscrepancy {
		t.Fatal("ReceiveShipment() discrepancy = false, want true")
	}
	if receptions.finalizeInput.ShipmentID != 501 {
		t.Fatalf("finalize shipment_id = %d, want 501", receptions.finalizeInput.ShipmentID)
	}
	if len(receptions.finalizeInput.Lines) != 2 {
		t.Fatalf("finalize lines = %d, want 2", len(receptions.finalizeInput.Lines))
	}
	if len(movements.savedEntries) != 2 {
		t.Fatalf("saved movement entries = %d, want 2", len(movements.savedEntries))
	}
	if movements.savedEntries[0].HeadquartersID != 7 || movements.savedEntries[1].HeadquartersID != 7 {
		t.Fatalf("movement headquarters = %+v, want regional headquarters 7", movements.savedEntries)
	}
	if movements.savedEntries[0].QuantityDelta != 25 {
		t.Fatalf("first movement quantity_delta = %d, want 25", movements.savedEntries[0].QuantityDelta)
	}
	if movements.savedEntries[1].QuantityDelta != 5 {
		t.Fatalf("second movement quantity_delta = %d, want 5", movements.savedEntries[1].QuantityDelta)
	}
	if movements.savedEntries[0].ShipmentReceptionLineID == nil || *movements.savedEntries[0].ShipmentReceptionLineID != 2001 {
		t.Fatalf("first movement shipment_reception_line_id = %v, want 2001", movements.savedEntries[0].ShipmentReceptionLineID)
	}
	if movements.savedEntries[1].ShipmentReceptionLineID == nil || *movements.savedEntries[1].ShipmentReceptionLineID != 2002 {
		t.Fatalf("second movement shipment_reception_line_id = %v, want 2002", movements.savedEntries[1].ShipmentReceptionLineID)
	}
}

func TestShipmentReceptionServiceReceiveShipmentRejectsOverReceipt(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{
		detail: InboundShipmentDetail{
			ID:                        501,
			DestinationHeadquartersID: 7,
			Status:                    ShipmentStatusPending,
			Lines: []InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryID: 10, ExpectedQuantity: 25},
			},
		},
	}
	service := NewShipmentReceptionService(receptions, &fakeMovementRepository{}, time.Now)

	_, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 26},
		},
	})
	if !errors.Is(err, ErrInvalidShipmentReception) {
		t.Fatalf("ReceiveShipment() error = %v, want %v", err, ErrInvalidShipmentReception)
	}
	if receptions.finalizeInput.ShipmentID != 0 {
		t.Fatalf("FinalizeShipmentReception() unexpectedly called with %+v", receptions.finalizeInput)
	}
}

func TestShipmentReceptionServiceReceiveShipmentRejectsMissingLineCoverage(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{
		detail: InboundShipmentDetail{
			ID:                        501,
			DestinationHeadquartersID: 7,
			Status:                    ShipmentStatusPending,
			Lines: []InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryID: 10, ExpectedQuantity: 25},
				{ShipmentLineID: 1002, CategoryID: 11, ExpectedQuantity: 8},
			},
		},
	}
	service := NewShipmentReceptionService(receptions, &fakeMovementRepository{}, time.Now)

	_, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 25},
		},
	})
	if !errors.Is(err, ErrInvalidShipmentReception) {
		t.Fatalf("ReceiveShipment() error = %v, want %v", err, ErrInvalidShipmentReception)
	}
}

func TestShipmentReceptionServiceReceiveShipmentRejectsAlreadyReceivedShipment(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{
		detail: InboundShipmentDetail{
			ID:                        501,
			DestinationHeadquartersID: 7,
			Status:                    ShipmentStatusReceived,
			Lines: []InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryID: 10, ExpectedQuantity: 25},
			},
		},
	}
	service := NewShipmentReceptionService(receptions, &fakeMovementRepository{}, time.Now)

	_, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 25},
		},
	})
	if !errors.Is(err, ErrShipmentAlreadyReceived) {
		t.Fatalf("ReceiveShipment() error = %v, want %v", err, ErrShipmentAlreadyReceived)
	}
}

func TestShipmentReceptionServiceReceiveShipmentRejectsOutOfScopeShipment(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{detailErr: sql.ErrNoRows}
	service := NewShipmentReceptionService(receptions, &fakeMovementRepository{}, time.Now)

	_, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 25},
		},
	})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("ReceiveShipment() error = %v, want sql.ErrNoRows", err)
	}
}

func TestShipmentReceptionServiceReceiveShipmentDoesNotRollbackCommittedReceptionWhenNotifierFails(t *testing.T) {
	receptions := &fakeInboundShipmentRepository{
		detail: InboundShipmentDetail{
			ID:                        501,
			OriginHeadquartersID:      1,
			OriginHeadquartersName:    "Центральный штаб",
			DestinationHeadquartersID: 7,
			Status:                    ShipmentStatusPending,
			Lines: []InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25},
			},
		},
		finalize: SavedShipmentReception{
			ReceptionID: 901,
			LineIDs:     []int64{2001},
		},
	}
	movements := &fakeMovementRepository{}
	notifier := &fakeDiscrepancyNotifier{err: errors.New("vk failed")}
	service := NewShipmentReceptionServiceWithDependencies(receptions, movements, time.Now, noopTransactor{}, notifier)

	result, err := service.ReceiveShipment(context.Background(), ReceiveShipmentCommand{
		ShipmentID:                501,
		DestinationHeadquartersID: 7,
		ActorUserID:               22,
		Lines: []ReceiveShipmentLine{
			{ShipmentLineID: 1001, ActualQuantity: 20},
		},
	})
	if err != nil {
		t.Fatalf("ReceiveShipment() error = %v, want nil", err)
	}
	if result.ReceptionID != 901 {
		t.Fatalf("ReceiveShipment() reception id = %d, want 901", result.ReceptionID)
	}
	if notifier.calls != 1 {
		t.Fatalf("NotifyShipmentDiscrepancy() calls = %d, want 1", notifier.calls)
	}
	if len(movements.savedEntries) != 1 {
		t.Fatalf("movement entries = %d, want 1", len(movements.savedEntries))
	}
}
