package inventory

import (
	"context"
	"database/sql"
)

type SQLLedgerRepository struct {
	db *sql.DB
}

func NewSQLLedgerRepository(db *sql.DB) *SQLLedgerRepository {
	return &SQLLedgerRepository{db: db}
}

func (r *SQLLedgerRepository) ListCentralStock(ctx context.Context, headquartersID int64) ([]CentralStockRow, error) {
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

	stockRows := make([]CentralStockRow, 0)
	for rows.Next() {
		var row CentralStockRow
		if err := rows.Scan(&row.CategoryID, &row.CategoryName, &row.UnitOfMeasure, &row.Quantity); err != nil {
			return nil, err
		}

		stockRows = append(stockRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return stockRows, nil
}
