package access

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestRepositoryListCentralAdminsAtCentralHeadquarters(t *testing.T) {
	t.Parallel()

	db := mustPrepareAccessTestDB(t)
	ctx := accessTestContext(t)

	centralHQID := insertAccessHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertAccessHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	peerID := int64(481853242)

	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "central-bound",
		role:           "central_admin",
		headquartersID: centralHQID,
		vkPeerID:       &peerID,
		isActive:       true,
	})
	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "central-unbound",
		role:           "central_admin",
		headquartersID: centralHQID,
		isActive:       true,
	})
	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "central-inactive",
		role:           "central_admin",
		headquartersID: centralHQID,
		isActive:       false,
	})
	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "regional-admin",
		role:           "regional_admin",
		headquartersID: regionalHQID,
		isActive:       true,
	})

	rows, err := NewRepository(db).ListCentralAdminsAtCentralHeadquarters(ctx)

	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "central-bound", rows[0].Login)
	require.NotNil(t, rows[0].VKPeerID)
	require.Equal(t, peerID, *rows[0].VKPeerID)
	require.Equal(t, "central-unbound", rows[1].Login)
	require.Nil(t, rows[1].VKPeerID)
}

const defaultAccessTestDSN = "postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable"

type accessUserSeed struct {
	login          string
	role           string
	headquartersID int64
	vkPeerID       *int64
	isActive       bool
}

func mustPrepareAccessTestDB(t *testing.T) *sql.DB {
	t.Helper()

	ctx := accessTestContext(t)
	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = defaultAccessTestDSN
	}

	adminDB, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = adminDB.Close()
	})

	require.NoError(t, adminDB.PingContext(ctx))

	schemaName := accessTestSchemaName(t.Name())
	_, err = adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	testDSN := accessTestDSNWithSearchPath(t, dsn, schemaName)
	db, err := sql.Open("pgx", testDSN)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})

	require.NoError(t, db.PingContext(ctx))
	require.NoError(t, goose.SetDialect("postgres"))
	require.NoError(t, goose.UpContext(ctx, db, accessMigrationsDir()))

	return db
}

func accessTestContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func accessMigrationsDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "db/migrations"
	}

	return filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations")
}

func accessTestSchemaName(testName string) string {
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	safeName := strings.ToLower(replacer.Replace(testName))
	return fmt.Sprintf("access_%d_%s", time.Now().UnixNano(), safeName)
}

func accessTestDSNWithSearchPath(t *testing.T, rawDSN, schemaName string) string {
	t.Helper()

	parsed, err := url.Parse(rawDSN)
	require.NoError(t, err)

	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func insertAccessHeadquarters(t *testing.T, ctx context.Context, db *sql.DB, name, code, kind string) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO headquarters (name, code, kind)
VALUES ($1, $2, $3)
RETURNING id
`, name, code, kind).Scan(&id)
	require.NoError(t, err)

	return id
}

func insertAccessUserAccount(t *testing.T, ctx context.Context, db *sql.DB, seed accessUserSeed) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO user_account (login, password_hash, role, headquarters_id, vk_peer_id, is_active)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id
`, seed.login, "hash", seed.role, seed.headquartersID, seed.vkPeerID, seed.isActive).Scan(&id)
	require.NoError(t, err)

	return id
}
