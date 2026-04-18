package inventory

import (
	"context"
	"testing"
)

type fakeLedgerRepository struct {
	rows []CentralStockRow
	err  error
}

func (f *fakeLedgerRepository) ListCentralStock(_ context.Context, headquartersID int64) ([]CentralStockRow, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]CentralStockRow(nil), f.rows...), nil
}

func TestServiceCentralStockReturnsDerivedRowsFromLedger(t *testing.T) {
	repo := &fakeLedgerRepository{
		rows: []CentralStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 25},
			{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottles", Quantity: 10},
		},
	}
	service := NewService(repo)

	rows, err := service.CentralStock(context.Background(), 1)
	if err != nil {
		t.Fatalf("CentralStock() error = %v, want nil", err)
	}
	if len(rows) != 2 {
		t.Fatalf("CentralStock() rows = %d, want 2", len(rows))
	}
	if rows[0].CategoryName != "Rice" {
		t.Fatalf("CentralStock() first category = %q, want %q", rows[0].CategoryName, "Rice")
	}
	if rows[0].UnitOfMeasure != "kg" {
		t.Fatalf("CentralStock() first unit = %q, want %q", rows[0].UnitOfMeasure, "kg")
	}
	if rows[0].Quantity != 25 {
		t.Fatalf("CentralStock() first quantity = %d, want %d", rows[0].Quantity, 25)
	}
}

func TestServiceCentralStockRejectsMissingHeadquartersID(t *testing.T) {
	service := NewService(&fakeLedgerRepository{})

	_, err := service.CentralStock(context.Background(), 0)
	if err == nil {
		t.Fatal("CentralStock() error = nil, want validation error")
	}
}
