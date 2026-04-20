package reference

import (
	"context"
	"database/sql"

	platformsqltx "github.com/Nidnepel/aid-accounting-system/internal/platform/sqltx"
)

type SQLCategoryRepository struct {
	db *sql.DB
}

type SQLHeadquartersRepository struct {
	db *sql.DB
}

type SQLThresholdRepository struct {
	db *sql.DB
	tx *sql.Tx
}

func NewSQLCategoryRepository(db *sql.DB) *SQLCategoryRepository {
	return &SQLCategoryRepository{db: db}
}

func NewSQLHeadquartersRepository(db *sql.DB) *SQLHeadquartersRepository {
	return &SQLHeadquartersRepository{db: db}
}

func NewSQLThresholdRepository(db *sql.DB) *SQLThresholdRepository {
	return &SQLThresholdRepository{db: db}
}

func (r *SQLThresholdRepository) WithTx(tx *sql.Tx) *SQLThresholdRepository {
	return &SQLThresholdRepository{db: r.db, tx: tx}
}

func (r *SQLCategoryRepository) ListCategories(ctx context.Context) ([]Category, error) {
	const query = `
SELECT id, name, unit_of_measure
FROM category
ORDER BY name ASC
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	categories := make([]Category, 0)
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name, &category.UnitOfMeasure); err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *SQLHeadquartersRepository) ListRegionalHeadquarters(ctx context.Context) ([]Headquarters, error) {
	const query = `
SELECT id, name, code, kind
FROM headquarters
WHERE kind = 'regional'
ORDER BY name ASC
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	headquarters := make([]Headquarters, 0)
	for rows.Next() {
		var row Headquarters
		if err := rows.Scan(&row.ID, &row.Name, &row.Code, &row.Kind); err != nil {
			return nil, err
		}

		headquarters = append(headquarters, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return headquarters, nil
}

func (r *SQLThresholdRepository) ThresholdSettings(ctx context.Context, headquartersID int64) ([]ThresholdSetting, error) {
	const query = `
SELECT
    c.id,
    c.name,
    c.unit_of_measure,
    lst.quantity
FROM category c
LEFT JOIN low_stock_threshold lst
    ON lst.category_id = c.id
   AND lst.headquarters_id = $1
ORDER BY c.name ASC
`

	rows, err := platformsqltx.QueryContext(ctx, r.db, r.tx, query, headquartersID)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	settings := make([]ThresholdSetting, 0)
	for rows.Next() {
		var setting ThresholdSetting
		var threshold sql.NullInt64
		if err := rows.Scan(&setting.CategoryID, &setting.CategoryName, &setting.UnitOfMeasure, &threshold); err != nil {
			return nil, err
		}
		if threshold.Valid {
			setting.ThresholdQuantity = &threshold.Int64
		}
		settings = append(settings, setting)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *SQLThresholdRepository) ReplaceThresholds(ctx context.Context, headquartersID int64, rows []SaveThresholdInput) error {
	const deleteQuery = `
DELETE FROM low_stock_threshold
WHERE headquarters_id = $1
`
	if _, err := platformsqltx.ExecContext(ctx, r.db, r.tx, deleteQuery, headquartersID); err != nil {
		return err
	}

	const insertQuery = `
INSERT INTO low_stock_threshold (headquarters_id, category_id, quantity)
VALUES ($1, $2, $3)
`
	for _, row := range rows {
		if row.Quantity == nil {
			continue
		}
		if _, err := platformsqltx.ExecContext(ctx, r.db, r.tx, insertQuery, headquartersID, row.CategoryID, *row.Quantity); err != nil {
			return err
		}
	}

	return nil
}
