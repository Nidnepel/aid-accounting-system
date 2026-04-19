package platform

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildContainerBuildsRuntimeGraph(t *testing.T) {
	t.Parallel()

	cfg := Config{
		AppPort:       "18080",
		DatabaseDSN:   applicationTestDSN(t),
		SessionSecret: "test-session-secret",
		StorageRoot:   t.TempDir(),
		AppTimezone:   "Europe/Moscow",
	}

	container, err := buildContainer(cfg)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = container.db.Close()
	})

	require.NotNil(t, container.logger)
	require.NotNil(t, container.timezone)
	require.Equal(t, "Europe/Moscow", container.timezone.String())
	require.NotNil(t, container.db)
	require.NotNil(t, container.server)
	require.Equal(t, ":18080", container.server.Addr)

	_, err = os.Stat(cfg.StorageRoot)
	require.NoError(t, err)
	require.NoError(t, container.db.PingContext(testContext(t)))
}

func applicationTestDSN(t *testing.T) string {
	t.Helper()

	ctx := testContext(t)
	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = defaultSchemaTestDSN
	}

	adminDB, err := openDatabase(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = adminDB.Close()
	})

	schemaName := schemaTestSchemaName(t.Name())
	_, err = adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	testDSN := schemaTestDSNWithSearchPath(t, dsn, schemaName)
	return testDSN
}
