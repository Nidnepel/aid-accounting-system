package reference

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeHeadquartersStore struct {
	headquarters    []Headquarters
	headquartersRow Headquarters
	headquartersErr error
	createResult    Headquarters
	createErr       error
	updateResult    Headquarters
	updateErr       error
	createdName     string
	createdCode     string
	updatedID       int64
	updatedName     string
	updatedCode     string
	requestedID     int64
}

func (f *fakeHeadquartersStore) ListHeadquarters(_ context.Context) ([]Headquarters, error) {
	return append([]Headquarters(nil), f.headquarters...), nil
}

func (f *fakeHeadquartersStore) ListRegionalHeadquarters(_ context.Context) ([]Headquarters, error) {
	rows := make([]Headquarters, 0, len(f.headquarters))
	for _, headquarters := range f.headquarters {
		if headquarters.Kind == "regional" {
			rows = append(rows, headquarters)
		}
	}

	return rows, nil
}

func (f *fakeHeadquartersStore) GetHeadquarters(_ context.Context, id int64) (Headquarters, error) {
	f.requestedID = id
	if f.headquartersErr != nil {
		return Headquarters{}, f.headquartersErr
	}

	return f.headquartersRow, nil
}

func (f *fakeHeadquartersStore) CreateRegionalHeadquarters(_ context.Context, name, code string) (Headquarters, error) {
	f.createdName = name
	f.createdCode = code
	if f.createErr != nil {
		return Headquarters{}, f.createErr
	}

	return f.createResult, nil
}

func (f *fakeHeadquartersStore) UpdateHeadquarters(_ context.Context, id int64, name, code string) (Headquarters, error) {
	f.updatedID = id
	f.updatedName = name
	f.updatedCode = code
	if f.updateErr != nil {
		return Headquarters{}, f.updateErr
	}

	return f.updateResult, nil
}

func TestHeadquartersServiceCreateHeadquarters(t *testing.T) {
	t.Parallel()

	type deps struct {
		store *fakeHeadquartersStore
	}

	tests := []struct {
		name     string
		input    CreateHeadquartersInput
		prepare  func(d *deps)
		check    func(t *testing.T, d *deps, got Headquarters)
		checkErr func(t *testing.T, d *deps, err error)
	}{
		{
			name:  "creates regional headquarters with trimmed fields",
			input: CreateHeadquartersInput{Name: "  Штаб Восток ", Code: " east-hq  "},
			prepare: func(d *deps) {
				d.store.createResult = Headquarters{ID: 15, Name: "Штаб Восток", Code: "east-hq", Kind: "regional"}
			},
			check: func(t *testing.T, d *deps, got Headquarters) {
				t.Helper()
				require.Equal(t, "Штаб Восток", d.store.createdName)
				require.Equal(t, "east-hq", d.store.createdCode)
				require.Equal(t, Headquarters{ID: 15, Name: "Штаб Восток", Code: "east-hq", Kind: "regional"}, got)
			},
		},
		{
			name:  "rejects missing headquarters name",
			input: CreateHeadquartersInput{Name: " ", Code: "east-hq"},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidHeadquarters)
				require.Empty(t, d.store.createdName)
				require.Empty(t, d.store.createdCode)
			},
		},
		{
			name:  "rejects missing headquarters code",
			input: CreateHeadquartersInput{Name: "Штаб Восток", Code: " "},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidHeadquarters)
				require.Empty(t, d.store.createdName)
				require.Empty(t, d.store.createdCode)
			},
		},
		{
			name:  "propagates duplicate headquarters code",
			input: CreateHeadquartersInput{Name: "Штаб Восток", Code: "east-hq"},
			prepare: func(d *deps) {
				d.store.createErr = ErrHeadquartersCodeExists
			},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrHeadquartersCodeExists)
				require.Equal(t, "Штаб Восток", d.store.createdName)
				require.Equal(t, "east-hq", d.store.createdCode)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := deps{store: &fakeHeadquartersStore{}}
			if tt.prepare != nil {
				tt.prepare(&d)
			}

			service := NewHeadquartersService(d.store)
			got, err := service.CreateHeadquarters(context.Background(), tt.input)

			if tt.checkErr != nil {
				tt.checkErr(t, &d, err)
				return
			}

			require.NoError(t, err)
			tt.check(t, &d, got)
		})
	}
}

func TestHeadquartersServiceUpdateHeadquarters(t *testing.T) {
	t.Parallel()

	type deps struct {
		store *fakeHeadquartersStore
	}

	tests := []struct {
		name     string
		input    UpdateHeadquartersInput
		prepare  func(d *deps)
		check    func(t *testing.T, d *deps, got Headquarters)
		checkErr func(t *testing.T, d *deps, err error)
	}{
		{
			name:  "updates headquarters name and code with trimmed fields",
			input: UpdateHeadquartersInput{ID: 15, Name: "  Штаб Восток 2 ", Code: " east-hq-2 "},
			prepare: func(d *deps) {
				d.store.updateResult = Headquarters{ID: 15, Name: "Штаб Восток 2", Code: "east-hq-2", Kind: "regional"}
			},
			check: func(t *testing.T, d *deps, got Headquarters) {
				t.Helper()
				require.Equal(t, int64(15), d.store.updatedID)
				require.Equal(t, "Штаб Восток 2", d.store.updatedName)
				require.Equal(t, "east-hq-2", d.store.updatedCode)
				require.Equal(t, Headquarters{ID: 15, Name: "Штаб Восток 2", Code: "east-hq-2", Kind: "regional"}, got)
			},
		},
		{
			name:  "rejects missing headquarters id",
			input: UpdateHeadquartersInput{Name: "Штаб Восток", Code: "east-hq"},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidHeadquarters)
				require.Zero(t, d.store.updatedID)
			},
		},
		{
			name:  "rejects missing headquarters name",
			input: UpdateHeadquartersInput{ID: 15, Name: " ", Code: "east-hq"},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidHeadquarters)
				require.Zero(t, d.store.updatedID)
			},
		},
		{
			name:  "rejects missing headquarters code",
			input: UpdateHeadquartersInput{ID: 15, Name: "Штаб Восток", Code: " "},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInvalidHeadquarters)
				require.Zero(t, d.store.updatedID)
			},
		},
		{
			name:  "propagates duplicate headquarters code on update",
			input: UpdateHeadquartersInput{ID: 15, Name: "Штаб Восток", Code: "east-hq"},
			prepare: func(d *deps) {
				d.store.updateErr = ErrHeadquartersCodeExists
			},
			checkErr: func(t *testing.T, d *deps, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrHeadquartersCodeExists)
				require.Equal(t, int64(15), d.store.updatedID)
				require.Equal(t, "Штаб Восток", d.store.updatedName)
				require.Equal(t, "east-hq", d.store.updatedCode)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := deps{store: &fakeHeadquartersStore{}}
			if tt.prepare != nil {
				tt.prepare(&d)
			}

			service := NewHeadquartersService(d.store)
			got, err := service.UpdateHeadquarters(context.Background(), tt.input)

			if tt.checkErr != nil {
				tt.checkErr(t, &d, err)
				return
			}

			require.NoError(t, err)
			tt.check(t, &d, got)
		})
	}
}
