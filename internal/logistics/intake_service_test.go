package logistics

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeIntakeRepository struct {
	savedInput SaveIntakeInput
	returned   SavedIntake
	err        error
}

func (f *fakeIntakeRepository) SaveIntake(_ context.Context, input SaveIntakeInput) (SavedIntake, error) {
	if f.err != nil {
		return SavedIntake{}, f.err
	}

	f.savedInput = input
	return f.returned, nil
}

type fakeCategoryRepository struct {
	category Category
	err      error
}

func (f *fakeCategoryRepository) FindByID(_ context.Context, id int64) (Category, error) {
	if f.err != nil {
		return Category{}, f.err
	}
	if f.category.ID != id {
		return Category{}, errors.New("category not found")
	}

	return f.category, nil
}

type fakeMovementRepository struct {
	savedEntries []MovementEntryInput
	err          error
}

func (f *fakeMovementRepository) Append(_ context.Context, entries []MovementEntryInput) error {
	if f.err != nil {
		return f.err
	}

	f.savedEntries = append([]MovementEntryInput(nil), entries...)
	return nil
}

func TestServiceRegisterIntakePersistsDocumentAndMovementEntry(t *testing.T) {
	intakes := &fakeIntakeRepository{returned: SavedIntake{
		IntakeID: 101,
		LineIDs:  []int64{1001},
	}}
	categories := &fakeCategoryRepository{
		category: Category{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
	}
	movements := &fakeMovementRepository{}

	service := NewService(intakes, categories, movements, time.Now)

	result, err := service.RegisterIntake(context.Background(), RegisterIntakeCommand{
		ActorUserID:           55,
		CentralHeadquartersID: 1,
		Lines: []RegisterIntakeLine{
			{CategoryID: 10, Quantity: 25},
		},
	})
	if err != nil {
		t.Fatalf("RegisterIntake() error = %v, want nil", err)
	}

	if result.IntakeID != 101 {
		t.Fatalf("RegisterIntake() intake_id = %d, want 101", result.IntakeID)
	}
	if len(intakes.savedInput.Lines) != 1 {
		t.Fatalf("saved intake lines = %d, want 1", len(intakes.savedInput.Lines))
	}
	if got := intakes.savedInput.Lines[0].Quantity; got != 25 {
		t.Fatalf("saved intake quantity = %d, want 25", got)
	}
	if len(movements.savedEntries) != 1 {
		t.Fatalf("saved movement entries = %d, want 1", len(movements.savedEntries))
	}

	entry := movements.savedEntries[0]
	if entry.HeadquartersID != 1 {
		t.Fatalf("movement headquarters_id = %d, want 1", entry.HeadquartersID)
	}
	if entry.CategoryID != 10 {
		t.Fatalf("movement category_id = %d, want 10", entry.CategoryID)
	}
	if entry.QuantityDelta != 25 {
		t.Fatalf("movement quantity_delta = %d, want 25", entry.QuantityDelta)
	}
	if entry.IntakeLineID == nil {
		t.Fatal("movement intake_line_id = nil, want linked intake line")
	}
	if *entry.IntakeLineID != 1001 {
		t.Fatalf("movement intake_line_id = %d, want 1001", *entry.IntakeLineID)
	}
	if entry.ShipmentLineID != nil || entry.ShipmentReceptionLineID != nil || entry.DistributionLineID != nil {
		t.Fatal("movement linked non-intake source line, want intake-only linkage")
	}
}

func TestServiceRegisterIntakePersistsMultipleLinesAndMovementEntries(t *testing.T) {
	intakes := &fakeIntakeRepository{returned: SavedIntake{
		IntakeID: 101,
		LineIDs:  []int64{1001, 1002},
	}}
	categories := &fakeCategoryRepository{
		category: Category{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
	}
	movements := &fakeMovementRepository{}

	service := NewService(intakes, categories, movements, time.Now)

	result, err := service.RegisterIntake(context.Background(), RegisterIntakeCommand{
		ActorUserID:           55,
		CentralHeadquartersID: 1,
		Lines: []RegisterIntakeLine{
			{CategoryID: 10, Quantity: 25},
			{CategoryID: 10, Quantity: 5},
		},
	})
	if err != nil {
		t.Fatalf("RegisterIntake() error = %v, want nil", err)
	}
	if result.IntakeID != 101 {
		t.Fatalf("RegisterIntake() intake_id = %d, want 101", result.IntakeID)
	}
	if len(intakes.savedInput.Lines) != 2 {
		t.Fatalf("saved intake lines = %d, want 2", len(intakes.savedInput.Lines))
	}
	if len(movements.savedEntries) != 2 {
		t.Fatalf("saved movement entries = %d, want 2", len(movements.savedEntries))
	}
	if movements.savedEntries[0].IntakeLineID == nil || *movements.savedEntries[0].IntakeLineID != 1001 {
		t.Fatalf("first movement intake_line_id = %v, want 1001", movements.savedEntries[0].IntakeLineID)
	}
	if movements.savedEntries[1].IntakeLineID == nil || *movements.savedEntries[1].IntakeLineID != 1002 {
		t.Fatalf("second movement intake_line_id = %v, want 1002", movements.savedEntries[1].IntakeLineID)
	}
}

func TestServiceRegisterIntakeRejectsMissingLines(t *testing.T) {
	service := NewService(&fakeIntakeRepository{}, &fakeCategoryRepository{}, &fakeMovementRepository{}, time.Now)

	_, err := service.RegisterIntake(context.Background(), RegisterIntakeCommand{
		ActorUserID:           55,
		CentralHeadquartersID: 1,
	})
	if err == nil {
		t.Fatal("RegisterIntake() error = nil, want validation error")
	}
}

func TestServiceRegisterIntakeRejectsNonPositiveQuantity(t *testing.T) {
	service := NewService(
		&fakeIntakeRepository{returned: SavedIntake{
			IntakeID: 101,
			LineIDs:  []int64{1001},
		}},
		&fakeCategoryRepository{category: Category{ID: 10, Name: "Rice", UnitOfMeasure: "kg"}},
		&fakeMovementRepository{},
		time.Now,
	)

	_, err := service.RegisterIntake(context.Background(), RegisterIntakeCommand{
		ActorUserID:           55,
		CentralHeadquartersID: 1,
		Lines: []RegisterIntakeLine{
			{CategoryID: 10, Quantity: 0},
		},
	})
	if err == nil {
		t.Fatal("RegisterIntake() error = nil, want validation error")
	}
}
