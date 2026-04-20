package distribution

import (
	"context"
	"database/sql"
	"fmt"

	platformsqltx "github.com/Nidnepel/aid-accounting-system/internal/platform/sqltx"
)

type SQLDistributionRepository struct {
	db *sql.DB
	tx *sql.Tx
}

type SQLStockRepository struct {
	db *sql.DB
	tx *sql.Tx
}

func NewSQLDistributionRepository(db *sql.DB) *SQLDistributionRepository {
	return &SQLDistributionRepository{db: db}
}

func NewSQLStockRepository(db *sql.DB) *SQLStockRepository {
	return &SQLStockRepository{db: db}
}

func (r *SQLDistributionRepository) WithTx(tx *sql.Tx) *SQLDistributionRepository {
	return &SQLDistributionRepository{db: r.db, tx: tx}
}

func (r *SQLStockRepository) WithTx(tx *sql.Tx) *SQLStockRepository {
	return &SQLStockRepository{db: r.db, tx: tx}
}

func (r *SQLDistributionRepository) SaveDistribution(ctx context.Context, input SaveDistributionInput) (SavedDistribution, error) {
	const distributionQuery = `
INSERT INTO distribution (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`

	distributionID, err := platformsqltx.QueryRowContext(
		ctx,
		r.db,
		r.tx,
		distributionQuery,
		input.HeadquartersID,
		input.ActorUserID,
		input.CreatedAt,
	)
	if err != nil {
		return SavedDistribution{}, fmt.Errorf("insert distribution: %w", err)
	}

	const lineQuery = `
INSERT INTO distribution_line (distribution_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`

	lineIDs := make([]int64, 0, len(input.Lines))
	for _, line := range input.Lines {
		lineID, err := platformsqltx.QueryRowContext(ctx, r.db, r.tx, lineQuery, distributionID, line.CategoryID, line.Quantity)
		if err != nil {
			return SavedDistribution{}, fmt.Errorf("insert distribution line: %w", err)
		}
		lineIDs = append(lineIDs, lineID)
	}

	return SavedDistribution{DistributionID: distributionID, LineIDs: lineIDs}, nil
}

func (r *SQLStockRepository) ListAvailableStock(ctx context.Context, headquartersID int64) ([]AvailableStockRow, error) {
	const query = `
SELECT
    me.category_id,
    SUM(me.quantity_delta) AS quantity
FROM movement_entry me
WHERE me.headquarters_id = $1
GROUP BY me.category_id
HAVING SUM(me.quantity_delta) > 0
ORDER BY me.category_id ASC
`

	rows, err := platformsqltx.QueryContext(ctx, r.db, r.tx, query, headquartersID)
	if err != nil {
		return nil, fmt.Errorf("list distribution stock: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	stockRows := make([]AvailableStockRow, 0)
	for rows.Next() {
		var row AvailableStockRow
		if err := rows.Scan(&row.CategoryID, &row.Quantity); err != nil {
			return nil, fmt.Errorf("scan distribution stock row: %w", err)
		}
		stockRows = append(stockRows, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate distribution stock rows: %w", err)
	}

	return stockRows, nil
}
