package sqltx

import (
	"context"
	"database/sql"
)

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

func ExecContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (sql.Result, error) {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.ExecContext(ctx, query, args...)
	}

	return db.ExecContext(ctx, query, args...)
}

func QueryRowContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (int64, error) {
	row := RowScanner(db, tx, ctx, query, args...)

	var id int64
	if err := row.Scan(&id); err != nil {
		return 0, err
	}

	return id, nil
}

type ScanRow interface {
	Scan(dest ...any) error
}

func RowScanner(db *sql.DB, tx *sql.Tx, ctx context.Context, query string, args ...any) ScanRow {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.QueryRowContext(ctx, query, args...)
	}

	return db.QueryRowContext(ctx, query, args...)
}

func QueryContext(ctx context.Context, db *sql.DB, tx *sql.Tx, query string, args ...any) (*sql.Rows, error) {
	if tx == nil {
		tx = txFromContext(ctx)
	}
	if tx != nil {
		return tx.QueryContext(ctx, query, args...)
	}

	return db.QueryContext(ctx, query, args...)
}
