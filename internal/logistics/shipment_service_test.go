package logistics

import (
	"context"
	"testing"
	"time"
)

type fakeShipmentStockRepository struct {
	rows []AvailableStockRow
	err  error
}

func (f *fakeShipmentStockRepository) ListAvailableStock(_ context.Context, headquartersID int64) ([]AvailableStockRow, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]AvailableStockRow(nil), f.rows...), nil
}

type fakeShipmentRepository struct {
	savedInput SaveShipmentInput
	returned   SavedShipment
	pending    []PendingShipment
	detail     ShipmentDetail
	err        error
}

func (f *fakeShipmentRepository) SaveShipment(_ context.Context, input SaveShipmentInput) (SavedShipment, error) {
	if f.err != nil {
		return SavedShipment{}, f.err
	}

	f.savedInput = input
	return f.returned, nil
}

func (f *fakeShipmentRepository) ListPendingShipments(_ context.Context, originHeadquartersID int64) ([]PendingShipment, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]PendingShipment(nil), f.pending...), nil
}

func (f *fakeShipmentRepository) FindShipmentDetail(_ context.Context, shipmentID, originHeadquartersID int64) (ShipmentDetail, error) {
	if f.err != nil {
		return ShipmentDetail{}, f.err
	}

	return f.detail, nil
}

func TestShipmentServiceCreateShipmentPersistsDocumentAndDeductsStock(t *testing.T) {
	shipments := &fakeShipmentRepository{returned: SavedShipment{
		ShipmentID: 501,
		LineIDs:    []int64{1001, 1002},
	}}
	stock := &fakeShipmentStockRepository{
		rows: []AvailableStockRow{
			{CategoryID: 10, Quantity: 30},
			{CategoryID: 11, Quantity: 12},
		},
	}
	movements := &fakeMovementRepository{}

	service := NewShipmentService(shipments, stock, movements, time.Now)

	result, err := service.CreateShipment(context.Background(), CreateShipmentCommand{
		ActorUserID:               55,
		OriginHeadquartersID:      1,
		DestinationHeadquartersID: 7,
		Lines: []CreateShipmentLine{
			{CategoryID: 10, Quantity: 25},
			{CategoryID: 11, Quantity: 8},
		},
	})
	if err != nil {
		t.Fatalf("CreateShipment() error = %v, want nil", err)
	}

	if result.ShipmentID != 501 {
		t.Fatalf("CreateShipment() shipment_id = %d, want 501", result.ShipmentID)
	}
	if shipments.savedInput.OriginHeadquartersID != 1 {
		t.Fatalf("saved shipment origin_headquarters_id = %d, want 1", shipments.savedInput.OriginHeadquartersID)
	}
	if shipments.savedInput.DestinationHeadquartersID != 7 {
		t.Fatalf("saved shipment destination_headquarters_id = %d, want 7", shipments.savedInput.DestinationHeadquartersID)
	}
	if shipments.savedInput.Status != ShipmentStatusPending {
		t.Fatalf("saved shipment status = %q, want %q", shipments.savedInput.Status, ShipmentStatusPending)
	}
	if len(shipments.savedInput.Lines) != 2 {
		t.Fatalf("saved shipment lines = %d, want 2", len(shipments.savedInput.Lines))
	}
	if len(movements.savedEntries) != 2 {
		t.Fatalf("saved movement entries = %d, want 2", len(movements.savedEntries))
	}
	if movements.savedEntries[0].QuantityDelta != -25 {
		t.Fatalf("first movement quantity_delta = %d, want -25", movements.savedEntries[0].QuantityDelta)
	}
	if movements.savedEntries[1].QuantityDelta != -8 {
		t.Fatalf("second movement quantity_delta = %d, want -8", movements.savedEntries[1].QuantityDelta)
	}
	if movements.savedEntries[0].ShipmentLineID == nil || *movements.savedEntries[0].ShipmentLineID != 1001 {
		t.Fatalf("first movement shipment_line_id = %v, want 1001", movements.savedEntries[0].ShipmentLineID)
	}
	if movements.savedEntries[1].ShipmentLineID == nil || *movements.savedEntries[1].ShipmentLineID != 1002 {
		t.Fatalf("second movement shipment_line_id = %v, want 1002", movements.savedEntries[1].ShipmentLineID)
	}
}

func TestShipmentServiceCreateShipmentRejectsInsufficientStock(t *testing.T) {
	shipments := &fakeShipmentRepository{returned: SavedShipment{
		ShipmentID: 501,
		LineIDs:    []int64{1001},
	}}
	stock := &fakeShipmentStockRepository{
		rows: []AvailableStockRow{
			{CategoryID: 10, Quantity: 5},
		},
	}
	movements := &fakeMovementRepository{}

	service := NewShipmentService(shipments, stock, movements, time.Now)

	_, err := service.CreateShipment(context.Background(), CreateShipmentCommand{
		ActorUserID:               55,
		OriginHeadquartersID:      1,
		DestinationHeadquartersID: 7,
		Lines: []CreateShipmentLine{
			{CategoryID: 10, Quantity: 10},
		},
	})
	if err == nil {
		t.Fatal("CreateShipment() error = nil, want insufficient-stock rejection")
	}
	if shipments.savedInput.OriginHeadquartersID != 0 {
		t.Fatalf("shipment save unexpectedly happened: %+v", shipments.savedInput)
	}
	if len(movements.savedEntries) != 0 {
		t.Fatalf("movement entries were saved = %d, want 0", len(movements.savedEntries))
	}
}

func TestShipmentServicePendingShipmentsReturnsPendingOnlyView(t *testing.T) {
	shipments := &fakeShipmentRepository{
		pending: []PendingShipment{
			{ID: 501, DestinationHeadquartersName: "Региональный штаб 1", Status: ShipmentStatusPending, TotalLines: 2},
		},
	}
	service := NewShipmentService(shipments, &fakeShipmentStockRepository{}, &fakeMovementRepository{}, time.Now)

	rows, err := service.PendingShipments(context.Background(), 1)
	if err != nil {
		t.Fatalf("PendingShipments() error = %v, want nil", err)
	}
	if len(rows) != 1 {
		t.Fatalf("PendingShipments() rows = %d, want 1", len(rows))
	}
	if rows[0].Status != ShipmentStatusPending {
		t.Fatalf("PendingShipments() first status = %q, want %q", rows[0].Status, ShipmentStatusPending)
	}
	if rows[0].DestinationHeadquartersName != "Региональный штаб 1" {
		t.Fatalf("PendingShipments() first destination = %q, want %q", rows[0].DestinationHeadquartersName, "Региональный штаб 1")
	}
}
