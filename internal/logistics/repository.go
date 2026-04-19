package logistics

import (
	"context"
	"database/sql"
	"fmt"
)

type SQLIntakeRepository struct {
	db *sql.DB
	tx *sql.Tx
}

type SQLCategoryRepository struct {
	db *sql.DB
	tx *sql.Tx
}

type SQLMovementRepository struct {
	db *sql.DB
	tx *sql.Tx
}

func NewSQLIntakeRepository(db *sql.DB) *SQLIntakeRepository {
	return &SQLIntakeRepository{db: db}
}

func NewSQLCategoryRepository(db *sql.DB) *SQLCategoryRepository {
	return &SQLCategoryRepository{db: db}
}

func NewSQLMovementRepository(db *sql.DB) *SQLMovementRepository {
	return &SQLMovementRepository{db: db}
}

func (r *SQLIntakeRepository) WithTx(tx *sql.Tx) *SQLIntakeRepository {
	return &SQLIntakeRepository{db: r.db, tx: tx}
}

func (r *SQLCategoryRepository) WithTx(tx *sql.Tx) *SQLCategoryRepository {
	return &SQLCategoryRepository{db: r.db, tx: tx}
}

func (r *SQLMovementRepository) WithTx(tx *sql.Tx) *SQLMovementRepository {
	return &SQLMovementRepository{db: r.db, tx: tx}
}

func (r *SQLIntakeRepository) SaveIntake(ctx context.Context, input SaveIntakeInput) (SavedIntake, error) {
	const intakeQuery = `
INSERT INTO intake (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`
	intakeID, err := queryRowContext(
		ctx,
		r.db,
		r.tx,
		intakeQuery,
		input.HeadquartersID,
		input.ActorUserID,
		input.CreatedAt,
	)
	if err != nil {
		return SavedIntake{}, fmt.Errorf("insert intake: %w", err)
	}

	const lineQuery = `
INSERT INTO intake_line (intake_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`
	lineIDs := make([]int64, 0, len(input.Lines))
	for _, line := range input.Lines {
		lineID, err := queryRowContext(ctx, r.db, r.tx, lineQuery, intakeID, line.CategoryID, line.Quantity)
		if err != nil {
			return SavedIntake{}, fmt.Errorf("insert intake line: %w", err)
		}
		lineIDs = append(lineIDs, lineID)
	}

	return SavedIntake{IntakeID: intakeID, LineIDs: lineIDs}, nil
}

func (r *SQLCategoryRepository) FindByID(ctx context.Context, id int64) (Category, error) {
	const query = `
SELECT id, name, unit_of_measure
FROM category
WHERE id = $1
`
	row := rowScanner(r.db, r.tx, ctx, query, id)

	var category Category
	if err := row.Scan(&category.ID, &category.Name, &category.UnitOfMeasure); err != nil {
		return Category{}, err
	}

	return category, nil
}

func (r *SQLMovementRepository) Append(ctx context.Context, entries []MovementEntryInput) error {
	const query = `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
`
	for _, entry := range entries {
		if _, err := execContext(
			ctx,
			r.db,
			r.tx,
			query,
			entry.HeadquartersID,
			entry.CategoryID,
			entry.ActorUserID,
			entry.QuantityDelta,
			nullableInt64(entry.IntakeLineID),
			nullableInt64(entry.ShipmentLineID),
			nullableInt64(entry.ShipmentReceptionLineID),
			nullableInt64(entry.DistributionLineID),
			entry.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert movement entry: %w", err)
		}
	}

	return nil
}

type SQLTransactor struct {
	db *sql.DB
}

func NewSQLTransactor(db *sql.DB) *SQLTransactor {
	return &SQLTransactor{db: db}
}

func (t *SQLTransactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	txCtx := context.WithValue(ctx, txContextKey{}, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

type txContextKey struct{}

func txFromContext(ctx context.Context) *sql.Tx {
	tx, _ := ctx.Value(txContextKey{}).(*sql.Tx)
	return tx
}

func execContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (sql.Result, error) {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.ExecContext(ctx, query, args...)
	}

	return db.ExecContext(ctx, query, args...)
}

func queryRowContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (int64, error) {
	row := rowScanner(db, tx, ctx, query, args...)

	var id int64
	if err := row.Scan(&id); err != nil {
		return 0, err
	}

	return id, nil
}

type scanRow interface {
	Scan(dest ...any) error
}

func rowScanner(db *sql.DB, tx *sql.Tx, ctx context.Context, query string, args ...any) scanRow {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.QueryRowContext(ctx, query, args...)
	}

	return db.QueryRowContext(ctx, query, args...)
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}

	return *value
}
