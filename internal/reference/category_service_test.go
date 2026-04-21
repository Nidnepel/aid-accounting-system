package reference

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeCategoryStore struct {
	categories   []Category
	category     Category
	categoryErr  error
	createResult Category
	createErr    error
	updateResult Category
	updateErr    error

	createdName string
	createdUnit string
	updatedID   int64
	updatedName string
	requestedID int64
}

func (f *fakeCategoryStore) ListCategories(_ context.Context) ([]Category, error) {
	return append([]Category(nil), f.categories...), nil
}

func (f *fakeCategoryStore) GetCategory(_ context.Context, id int64) (Category, error) {
	f.requestedID = id
	if f.categoryErr != nil {
		return Category{}, f.categoryErr
	}

	return f.category, nil
}

func (f *fakeCategoryStore) CreateCategory(_ context.Context, name, unitOfMeasure string) (Category, error) {
	f.createdName = name
	f.createdUnit = unitOfMeasure
	if f.createErr != nil {
		return Category{}, f.createErr
	}

	return f.createResult, nil
}

func (f *fakeCategoryStore) UpdateCategoryName(_ context.Context, id int64, name string) (Category, error) {
	f.updatedID = id
	f.updatedName = name
	if f.updateErr != nil {
		return Category{}, f.updateErr
	}

	return f.updateResult, nil
}

func TestCategoryServiceCreateCategory(t *testing.T) {
	t.Parallel()

	type deps struct {
		store *fakeCategoryStore
	}

	tests := []struct {
		name     string
		input    CreateCategoryInput
		prepare  func(d *deps)
		check    func(t *testing.T, d *deps, got Category)
		checkErr func(t *testing.T, d *deps, err error)
	}{
		{
			name:  "creates category with trimmed fields",
			input: CreateCategoryInput{Name: "  Крупа ", UnitOfMeasure: " кг  "},
			prepare: func(d *deps) {
				d.store.createResult = Category{ID: 101, Name: "Крупа", UnitOfMeasure: "кг"}
			},
			check: func(t *testing.T, d *deps, got Category) {
				t.Helper()
				require.Equal(t, "Крупа", d.store.createdName)
				require.Equal(t, "кг", d.store.createdUnit)
				require.Equal(t, Category{ID: 101, Name: "Крупа", UnitOfMeasure: "кг"}, got)
			},
		},
		{
			name:  "rejects missing name",
			input: CreateCategoryInput{Name: "   ", UnitOfMeasure: "кг"},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidCategory)
				require.Empty(t, d.store.createdName)
				require.Empty(t, d.store.createdUnit)
			},
		},
		{
			name:  "rejects missing unit of measure",
			input: CreateCategoryInput{Name: "Крупа", UnitOfMeasure: "   "},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidCategory)
				require.Empty(t, d.store.createdName)
				require.Empty(t, d.store.createdUnit)
			},
		},
		{
			name:  "propagates duplicate category name",
			input: CreateCategoryInput{Name: "Крупа", UnitOfMeasure: "кг"},
			prepare: func(d *deps) {
				d.store.createErr = ErrCategoryNameExists
			},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrCategoryNameExists)
				require.Equal(t, "Крупа", d.store.createdName)
				require.Equal(t, "кг", d.store.createdUnit)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := deps{store: &fakeCategoryStore{}}
			if tt.prepare != nil {
				tt.prepare(&d)
			}

			service := NewCategoryService(d.store)
			got, err := service.CreateCategory(context.Background(), tt.input)

			if tt.checkErr != nil {
				tt.checkErr(t, &d, err)
				return
			}

			require.NoError(t, err)
			tt.check(t, &d, got)
		})
	}
}

func TestCategoryServiceUpdateCategory(t *testing.T) {
	t.Parallel()

	type deps struct {
		store *fakeCategoryStore
	}

	tests := []struct {
		name     string
		input    UpdateCategoryInput
		prepare  func(d *deps)
		check    func(t *testing.T, d *deps, got Category)
		checkErr func(t *testing.T, d *deps, err error)
	}{
		{
			name:  "updates category name with trimmed value",
			input: UpdateCategoryInput{ID: 41, Name: "  Детское питание  "},
			prepare: func(d *deps) {
				d.store.updateResult = Category{ID: 41, Name: "Детское питание", UnitOfMeasure: "кор."}
			},
			check: func(t *testing.T, d *deps, got Category) {
				t.Helper()
				require.Equal(t, int64(41), d.store.updatedID)
				require.Equal(t, "Детское питание", d.store.updatedName)
				require.Equal(t, Category{ID: 41, Name: "Детское питание", UnitOfMeasure: "кор."}, got)
			},
		},
		{
			name:  "rejects missing category id",
			input: UpdateCategoryInput{Name: "Новое имя"},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidCategory)
				require.Zero(t, d.store.updatedID)
				require.Empty(t, d.store.updatedName)
			},
		},
		{
			name:  "rejects missing category name",
			input: UpdateCategoryInput{ID: 41, Name: "   "},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidCategory)
				require.Zero(t, d.store.updatedID)
				require.Empty(t, d.store.updatedName)
			},
		},
		{
			name:  "propagates duplicate category name on update",
			input: UpdateCategoryInput{ID: 41, Name: "Повтор"},
			prepare: func(d *deps) {
				d.store.updateErr = ErrCategoryNameExists
			},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrCategoryNameExists)
				require.Equal(t, int64(41), d.store.updatedID)
				require.Equal(t, "Повтор", d.store.updatedName)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := deps{store: &fakeCategoryStore{}}
			if tt.prepare != nil {
				tt.prepare(&d)
			}

			service := NewCategoryService(d.store)
			got, err := service.UpdateCategory(context.Background(), tt.input)

			if tt.checkErr != nil {
				tt.checkErr(t, &d, err)
				return
			}

			require.NoError(t, err)
			tt.check(t, &d, got)
		})
	}
}
