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

type SQLShipmentRepository struct {
	db *sql.DB
	tx *sql.Tx
}

type SQLShipmentStockRepository struct {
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

func NewSQLShipmentRepository(db *sql.DB) *SQLShipmentRepository {
	return &SQLShipmentRepository{db: db}
}

func NewSQLShipmentStockRepository(db *sql.DB) *SQLShipmentStockRepository {
	return &SQLShipmentStockRepository{db: db}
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

func (r *SQLShipmentRepository) WithTx(tx *sql.Tx) *SQLShipmentRepository {
	return &SQLShipmentRepository{db: r.db, tx: tx}
}

func (r *SQLShipmentStockRepository) WithTx(tx *sql.Tx) *SQLShipmentStockRepository {
	return &SQLShipmentStockRepository{db: r.db, tx: tx}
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

func (r *SQLShipmentRepository) SaveShipment(ctx context.Context, input SaveShipmentInput) (SavedShipment, error) {
	const shipmentQuery = `
INSERT INTO shipment (origin_headquarters_id, destination_headquarters_id, actor_user_id, status, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`

	shipmentID, err := queryRowContext(
		ctx,
		r.db,
		r.tx,
		shipmentQuery,
		input.OriginHeadquartersID,
		input.DestinationHeadquartersID,
		input.ActorUserID,
		input.Status,
		input.CreatedAt,
	)
	if err != nil {
		return SavedShipment{}, fmt.Errorf("insert shipment: %w", err)
	}

	const lineQuery = `
INSERT INTO shipment_line (shipment_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`

	lineIDs := make([]int64, 0, len(input.Lines))
	for _, line := range input.Lines {
		lineID, err := queryRowContext(ctx, r.db, r.tx, lineQuery, shipmentID, line.CategoryID, line.Quantity)
		if err != nil {
			return SavedShipment{}, fmt.Errorf("insert shipment line: %w", err)
		}
		lineIDs = append(lineIDs, lineID)
	}

	return SavedShipment{ShipmentID: shipmentID, LineIDs: lineIDs}, nil
}

func (r *SQLShipmentRepository) ListPendingShipments(ctx context.Context, originHeadquartersID int64) ([]PendingShipment, error) {
	const query = `
SELECT
    s.id,
    s.destination_headquarters_id,
    h.name,
    s.status,
    COUNT(sl.id) AS total_lines,
    s.created_at
FROM shipment s
JOIN headquarters h ON h.id = s.destination_headquarters_id
LEFT JOIN shipment_line sl ON sl.shipment_id = s.id
WHERE s.origin_headquarters_id = $1
  AND s.status = $2
GROUP BY s.id, s.destination_headquarters_id, h.name, s.status, s.created_at
ORDER BY s.created_at DESC, s.id DESC
`

	rows, err := queryContext(ctx, r.db, r.tx, query, originHeadquartersID, ShipmentStatusPending)
	if err != nil {
		return nil, fmt.Errorf("list pending shipments: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	shipments := make([]PendingShipment, 0)
	for rows.Next() {
		var row PendingShipment
		if err := rows.Scan(
			&row.ID,
			&row.DestinationHeadquartersID,
			&row.DestinationHeadquartersName,
			&row.Status,
			&row.TotalLines,
			&row.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan pending shipment: %w", err)
		}

		shipments = append(shipments, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pending shipments: %w", err)
	}

	return shipments, nil
}

func (r *SQLShipmentRepository) FindShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (ShipmentDetail, error) {
	const shipmentQuery = `
SELECT
    s.id,
    s.origin_headquarters_id,
    s.destination_headquarters_id,
    h.name,
    s.status,
    s.created_at
FROM shipment s
JOIN headquarters h ON h.id = s.destination_headquarters_id
WHERE s.id = $1
  AND s.origin_headquarters_id = $2
`

	row := rowScanner(r.db, r.tx, ctx, shipmentQuery, shipmentID, originHeadquartersID)

	var detail ShipmentDetail
	if err := row.Scan(
		&detail.ID,
		&detail.OriginHeadquartersID,
		&detail.DestinationHeadquartersID,
		&detail.DestinationHeadquartersName,
		&detail.Status,
		&detail.CreatedAt,
	); err != nil {
		return ShipmentDetail{}, err
	}

	const linesQuery = `
SELECT
    sl.category_id,
    c.name,
    c.unit_of_measure,
    sl.quantity
FROM shipment_line sl
JOIN category c ON c.id = sl.category_id
WHERE sl.shipment_id = $1
ORDER BY sl.id ASC
`

	rows, err := queryContext(ctx, r.db, r.tx, linesQuery, shipmentID)
	if err != nil {
		return ShipmentDetail{}, fmt.Errorf("list shipment lines: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	lines := make([]ShipmentDetailLine, 0)
	for rows.Next() {
		var line ShipmentDetailLine
		if err := rows.Scan(&line.CategoryID, &line.CategoryName, &line.UnitOfMeasure, &line.Quantity); err != nil {
			return ShipmentDetail{}, fmt.Errorf("scan shipment line: %w", err)
		}
		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return ShipmentDetail{}, fmt.Errorf("iterate shipment lines: %w", err)
	}

	detail.Lines = lines
	return detail, nil
}

func (r *SQLShipmentRepository) ListInboundPendingShipments(ctx context.Context, headquartersID int64) ([]InboundPendingShipment, error) {
	const query = `
SELECT
    s.id,
    s.origin_headquarters_id,
    h.name,
    s.status,
    COUNT(sl.id) AS total_lines,
    s.created_at
FROM shipment s
JOIN headquarters h ON h.id = s.origin_headquarters_id
LEFT JOIN shipment_line sl ON sl.shipment_id = s.id
WHERE s.destination_headquarters_id = $1
  AND s.status = $2
GROUP BY s.id, s.origin_headquarters_id, h.name, s.status, s.created_at
ORDER BY s.created_at DESC, s.id DESC
`

	rows, err := queryContext(ctx, r.db, r.tx, query, headquartersID, ShipmentStatusPending)
	if err != nil {
		return nil, fmt.Errorf("list inbound pending shipments: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	shipments := make([]InboundPendingShipment, 0)
	for rows.Next() {
		var row InboundPendingShipment
		if err := rows.Scan(
			&row.ID,
			&row.OriginHeadquartersID,
			&row.OriginHeadquartersName,
			&row.Status,
			&row.TotalLines,
			&row.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan inbound pending shipment: %w", err)
		}
		shipments = append(shipments, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate inbound pending shipments: %w", err)
	}

	return shipments, nil
}

func (r *SQLShipmentRepository) FindInboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (InboundShipmentDetail, error) {
	const shipmentQuery = `
SELECT
    s.id,
    s.origin_headquarters_id,
    h.name,
    s.destination_headquarters_id,
    s.status,
    s.created_at
FROM shipment s
JOIN headquarters h ON h.id = s.origin_headquarters_id
WHERE s.id = $1
  AND s.destination_headquarters_id = $2
`

	row := rowScanner(r.db, r.tx, ctx, shipmentQuery, shipmentID, destinationHeadquartersID)

	var detail InboundShipmentDetail
	if err := row.Scan(
		&detail.ID,
		&detail.OriginHeadquartersID,
		&detail.OriginHeadquartersName,
		&detail.DestinationHeadquartersID,
		&detail.Status,
		&detail.CreatedAt,
	); err != nil {
		return InboundShipmentDetail{}, err
	}

	const linesQuery = `
SELECT
    sl.id,
    sl.category_id,
    c.name,
    c.unit_of_measure,
    sl.quantity,
    srl.actual_quantity
FROM shipment_line sl
JOIN category c ON c.id = sl.category_id
LEFT JOIN shipment_reception sr ON sr.shipment_id = sl.shipment_id
LEFT JOIN shipment_reception_line srl
    ON srl.shipment_reception_id = sr.id
   AND srl.shipment_line_id = sl.id
WHERE sl.shipment_id = $1
ORDER BY sl.id ASC
`

	rows, err := queryContext(ctx, r.db, r.tx, linesQuery, shipmentID)
	if err != nil {
		return InboundShipmentDetail{}, fmt.Errorf("list inbound shipment lines: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	lines := make([]InboundShipmentLine, 0)
	for rows.Next() {
		var line InboundShipmentLine
		var actualQuantity sql.NullInt64
		if err := rows.Scan(
			&line.ShipmentLineID,
			&line.CategoryID,
			&line.CategoryName,
			&line.UnitOfMeasure,
			&line.ExpectedQuantity,
			&actualQuantity,
		); err != nil {
			return InboundShipmentDetail{}, fmt.Errorf("scan inbound shipment line: %w", err)
		}
		if actualQuantity.Valid {
			value := actualQuantity.Int64
			line.ActualQuantity = &value
			if value < line.ExpectedQuantity {
				detail.HasDiscrepancy = true
			}
		}
		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return InboundShipmentDetail{}, fmt.Errorf("iterate inbound shipment lines: %w", err)
	}

	detail.Lines = lines
	return detail, nil
}

func (r *SQLShipmentRepository) FinalizeShipmentReception(ctx context.Context, input SaveShipmentReceptionInput) (SavedShipmentReception, error) {
	const updateQuery = `
UPDATE shipment
SET status = $1
WHERE id = $2
  AND destination_headquarters_id = $3
  AND status = $4
`

	updateResult, err := execContext(
		ctx,
		r.db,
		r.tx,
		updateQuery,
		ShipmentStatusReceived,
		input.ShipmentID,
		input.DestinationHeadquartersID,
		ShipmentStatusPending,
	)
	if err != nil {
		return SavedShipmentReception{}, fmt.Errorf("mark shipment received: %w", err)
	}
	rowsAffected, err := updateResult.RowsAffected()
	if err != nil {
		return SavedShipmentReception{}, fmt.Errorf("mark shipment received rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return SavedShipmentReception{}, ErrShipmentAlreadyReceived
	}

	const receptionQuery = `
INSERT INTO shipment_reception (shipment_id, headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3, $4)
RETURNING id
`

	receptionID, err := queryRowContext(
		ctx,
		r.db,
		r.tx,
		receptionQuery,
		input.ShipmentID,
		input.DestinationHeadquartersID,
		input.ActorUserID,
		input.CreatedAt,
	)
	if err != nil {
		return SavedShipmentReception{}, fmt.Errorf("insert shipment reception: %w", err)
	}

	const lineQuery = `
INSERT INTO shipment_reception_line (shipment_reception_id, shipment_line_id, actual_quantity)
VALUES ($1, $2, $3)
RETURNING id
`

	lineIDs := make([]int64, 0, len(input.Lines))
	for _, line := range input.Lines {
		lineID, err := queryRowContext(ctx, r.db, r.tx, lineQuery, receptionID, line.ShipmentLineID, line.ActualQuantity)
		if err != nil {
			return SavedShipmentReception{}, fmt.Errorf("insert shipment reception line: %w", err)
		}
		lineIDs = append(lineIDs, lineID)
	}

	return SavedShipmentReception{
		ReceptionID: receptionID,
		LineIDs:     lineIDs,
	}, nil
}

func (r *SQLShipmentStockRepository) ListAvailableStock(ctx context.Context, headquartersID int64) ([]AvailableStockRow, error) {
	const query = `
SELECT category_id, SUM(quantity_delta) AS quantity
FROM movement_entry
WHERE headquarters_id = $1
GROUP BY category_id
HAVING SUM(quantity_delta) > 0
`

	rows, err := queryContext(ctx, r.db, r.tx, query, headquartersID)
	if err != nil {
		return nil, fmt.Errorf("list available stock: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	stockRows := make([]AvailableStockRow, 0)
	for rows.Next() {
		var row AvailableStockRow
		if err := rows.Scan(&row.CategoryID, &row.Quantity); err != nil {
			return nil, fmt.Errorf("scan available stock: %w", err)
		}

		stockRows = append(stockRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate available stock: %w", err)
	}

	return stockRows, nil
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

func queryContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.QueryContext(ctx, query, args...)
	}

	return db.QueryContext(ctx, query, args...)
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}

	return *value
}
