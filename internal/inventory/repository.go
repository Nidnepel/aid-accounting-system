package inventory

import (
	"context"
	"database/sql"
)

type stockRow struct {
	categoryID    int64
	categoryName  string
	unitOfMeasure string
	quantity      int64
}

type SQLLedgerRepository struct {
	db *sql.DB
}

func NewSQLLedgerRepository(db *sql.DB) *SQLLedgerRepository {
	return &SQLLedgerRepository{db: db}
}

func (r *SQLLedgerRepository) ListCentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error) {
	baseRows, err := r.listStock(ctx, headquartersID)
	if err != nil {
		return nil, err
	}

	stockRows := make([]CentralStockRow, 0, len(baseRows))
	for _, row := range baseRows {
		stockRows = append(stockRows, CentralStockRow{
			CategoryID:    row.categoryID,
			CategoryName:  row.categoryName,
			UnitOfMeasure: row.unitOfMeasure,
			Quantity:      row.quantity,
		})
	}

	return stockRows, nil
}

func (r *SQLLedgerRepository) ListRegionalStock(ctx context.Context, headquartersID int64) ([]RegionalStockRow, error) {
	baseRows, err := r.listStock(ctx, headquartersID)
	if err != nil {
		return nil, err
	}

	stockRows := make([]RegionalStockRow, 0, len(baseRows))
	for _, row := range baseRows {
		stockRows = append(stockRows, RegionalStockRow{
			CategoryID:    row.categoryID,
			CategoryName:  row.categoryName,
			UnitOfMeasure: row.unitOfMeasure,
			Quantity:      row.quantity,
		})
	}

	return stockRows, nil
}

func (r *SQLLedgerRepository) listStock(ctx context.Context, headquartersID int64) ([]stockRow, error) {
	const query = `
SELECT
    me.category_id,
    c.name,
    c.unit_of_measure,
    SUM(me.quantity_delta) AS quantity
FROM movement_entry me
JOIN category c ON c.id = me.category_id
WHERE me.headquarters_id = $1
GROUP BY me.category_id, c.name, c.unit_of_measure
HAVING SUM(me.quantity_delta) > 0
ORDER BY c.name ASC
`
	rows, err := r.db.QueryContext(ctx, query, headquartersID)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	stockRows := make([]stockRow, 0)
	for rows.Next() {
		var row stockRow
		if err := rows.Scan(&row.categoryID, &row.categoryName, &row.unitOfMeasure, &row.quantity); err != nil {
			return nil, err
		}

		stockRows = append(stockRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return stockRows, nil
}
