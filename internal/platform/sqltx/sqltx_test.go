package sqltx

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

const defaultTestDSN = "postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable"

func TestSQLTransactorCommitsAndHelpersUseContextTransaction(t *testing.T) {
	t.Parallel()

	db := mustPrepareTestDB(t)
	ctx := testContext(t)
	tx := NewSQLTransactor(db)

	err := tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		_, err := ExecContext(txCtx, db, nil, `INSERT INTO sqltx_items (name) VALUES ($1)`, "rice")
		require.NoError(t, err)

		id, err := QueryRowContext(txCtx, db, nil, `SELECT id FROM sqltx_items WHERE name = $1`, "rice")
		require.NoError(t, err)
		require.NotZero(t, id)

		row := RowScanner(db, nil, txCtx, `SELECT name FROM sqltx_items WHERE id = $1`, id)
		var name string
		require.NoError(t, row.Scan(&name))
		require.Equal(t, "rice", name)

		rows, err := QueryContext(txCtx, db, nil, `SELECT name FROM sqltx_items`)
		require.NoError(t, err)
		defer func() {
			_ = rows.Close()
		}()

		require.True(t, rows.Next())
		require.NoError(t, rows.Scan(&name))
		require.Equal(t, "rice", name)

		return nil
	})
	require.NoError(t, err)

	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqltx_items`).Scan(&count))
	require.Equal(t, 1, count)
}

func TestSQLTransactorRollsBackOnError(t *testing.T) {
	t.Parallel()

	db := mustPrepareTestDB(t)
	ctx := testContext(t)
	tx := NewSQLTransactor(db)
	expectedErr := errors.New("rollback me")

	err := tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		_, execErr := ExecContext(txCtx, db, nil, `INSERT INTO sqltx_items (name) VALUES ($1)`, "water")
		require.NoError(t, execErr)
		return expectedErr
	})
	require.ErrorIs(t, err, expectedErr)

	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqltx_items`).Scan(&count))
	require.Zero(t, count)
}

func mustPrepareTestDB(t *testing.T) *sql.DB {
	t.Helper()

	ctx := testContext(t)
	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = defaultTestDSN
	}

	adminDB, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = adminDB.Close()
	})
	require.NoError(t, adminDB.PingContext(ctx))

	schemaName := testSchemaName(t.Name())
	_, err = adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	testDSN := testDSNWithSearchPath(t, dsn, schemaName)
	db, err := sql.Open("pgx", testDSN)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})
	require.NoError(t, db.PingContext(ctx))

	_, err = db.ExecContext(ctx, `
CREATE TABLE sqltx_items (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL
)
`)
	require.NoError(t, err)

	return db
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func testDSNWithSearchPath(t *testing.T, rawDSN, schemaName string) string {
	t.Helper()

	parsed, err := url.Parse(rawDSN)
	require.NoError(t, err)

	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func testSchemaName(testName string) string {
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	return strings.ToLower(fmt.Sprintf("sqltx_%d_%s", time.Now().UnixNano(), replacer.Replace(testName)))
}
