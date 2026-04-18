package logistics

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeIntakeRepository struct {
	savedInput SaveIntakeInput
	returnedID int64
	err        error
}

func (f *fakeIntakeRepository) SaveIntake(_ context.Context, input SaveIntakeInput) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}

	f.savedInput = input
	return f.returnedID, nil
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
	intakes := &fakeIntakeRepository{returnedID: 101}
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
	if entry.ReferenceType != MovementReferenceTypeIntake {
		t.Fatalf("movement reference_type = %q, want %q", entry.ReferenceType, MovementReferenceTypeIntake)
	}
	if entry.ReferenceID != 101 {
		t.Fatalf("movement reference_id = %d, want 101", entry.ReferenceID)
	}
	if entry.UnitOfMeasure != "kg" {
		t.Fatalf("movement unit_of_measure = %q, want %q", entry.UnitOfMeasure, "kg")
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
		&fakeIntakeRepository{returnedID: 101},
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
