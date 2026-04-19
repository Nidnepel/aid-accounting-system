package reference

import (
	"context"
	"database/sql"
)

type SQLCategoryRepository struct {
	db *sql.DB
}

type SQLHeadquartersRepository struct {
	db *sql.DB
}

func NewSQLCategoryRepository(db *sql.DB) *SQLCategoryRepository {
	return &SQLCategoryRepository{db: db}
}

func NewSQLHeadquartersRepository(db *sql.DB) *SQLHeadquartersRepository {
	return &SQLHeadquartersRepository{db: db}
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
