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

type accountRepository interface {
	ListAccounts(ctx context.Context) ([]UserAccount, error)
	GetAccount(ctx context.Context, id int64) (UserAccount, error)
	CreateAccount(ctx context.Context, login, passwordHash string, role Role, headquartersID int64, vkPeerID *int64) (UserAccount, error)
	UpdateAccount(ctx context.Context, id int64, login string, passwordHash *string, vkPeerID *int64, isActive bool) (UserAccount, error)
	CountActiveCentralAdmins(ctx context.Context) (int, error)
	FindCentralHeadquartersID(ctx context.Context) (int64, error)
	RegionalHeadquartersExists(ctx context.Context, headquartersID int64) (bool, error)
	GetHeadquartersName(ctx context.Context, headquartersID int64) (string, error)
}

func TestRepositoryImplementsAccountManagementQueries(t *testing.T) {
	t.Parallel()

	db := mustPrepareAccessTestDB(t)
	ctx := accessTestContext(t)
	repo := mustAccountRepository(t, NewRepository(db))

	centralHQID := insertAccessHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertAccessHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	peerID := int64(32543)

	createdCentral, err := repo.CreateAccount(ctx, "central-second", "hash-central", RoleCentralAdmin, centralHQID, &peerID)
	require.NoError(t, err)
	require.Equal(t, RoleCentralAdmin, createdCentral.Role)
	require.Equal(t, centralHQID, createdCentral.HeadquartersID)
	require.True(t, createdCentral.IsActive)

	createdRegional, err := repo.CreateAccount(ctx, "regional-second", "hash-regional", RoleRegionalAdmin, regionalHQID, nil)
	require.NoError(t, err)
	require.Equal(t, RoleRegionalAdmin, createdRegional.Role)
	require.Equal(t, regionalHQID, createdRegional.HeadquartersID)
	require.Nil(t, createdRegional.VKPeerID)

	rows, err := repo.ListAccounts(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "central-second", rows[0].Login)
	require.Equal(t, "regional-second", rows[1].Login)

	loadedCentral, err := repo.GetAccount(ctx, createdCentral.ID)
	require.NoError(t, err)
	require.Equal(t, createdCentral.Login, loadedCentral.Login)
	require.Equal(t, createdCentral.Role, loadedCentral.Role)
	require.Equal(t, createdCentral.HeadquartersID, loadedCentral.HeadquartersID)

	activeCentralAdmins, err := repo.CountActiveCentralAdmins(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, activeCentralAdmins)

	foundCentralHQID, err := repo.FindCentralHeadquartersID(ctx)
	require.NoError(t, err)
	require.Equal(t, centralHQID, foundCentralHQID)

	exists, err := repo.RegionalHeadquartersExists(ctx, regionalHQID)
	require.NoError(t, err)
	require.True(t, exists)

	headquartersName, err := repo.GetHeadquartersName(ctx, regionalHQID)
	require.NoError(t, err)
	require.Equal(t, "Regional HQ", headquartersName)
}

func TestRepositoryUpdateAccountPreservesRoutingCompatibility(t *testing.T) {
	t.Parallel()

	db := mustPrepareAccessTestDB(t)
	ctx := accessTestContext(t)
	repo := mustAccountRepository(t, NewRepository(db))

	centralHQID := insertAccessHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertAccessHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	peerID := int64(771122)

	targetID := insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "central-old",
		role:           "central_admin",
		headquartersID: centralHQID,
		vkPeerID:       &peerID,
		isActive:       true,
	})
	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "central-other",
		role:           "central_admin",
		headquartersID: centralHQID,
		isActive:       true,
	})
	insertAccessUserAccount(t, ctx, db, accessUserSeed{
		login:          "regional-old",
		role:           "regional_admin",
		headquartersID: regionalHQID,
		isActive:       true,
	})

	newPasswordHash := "hash-new"
	updated, err := repo.UpdateAccount(ctx, targetID, "central-new", &newPasswordHash, nil, false)
	require.NoError(t, err)
	require.Equal(t, "central-new", updated.Login)
	require.Nil(t, updated.VKPeerID)
	require.False(t, updated.IsActive)
	require.Equal(t, RoleCentralAdmin, updated.Role)
	require.Equal(t, centralHQID, updated.HeadquartersID)

	activeCentralRecipients, err := NewRepository(db).ListCentralAdminsAtCentralHeadquarters(ctx)
	require.NoError(t, err)
	require.Len(t, activeCentralRecipients, 1)
	require.Equal(t, "central-other", activeCentralRecipients[0].Login)

	activeRegionalRecipients, err := NewRepository(db).ListRegionalAdminsByHeadquarters(ctx, regionalHQID)
	require.NoError(t, err)
	require.Len(t, activeRegionalRecipients, 1)
	require.Equal(t, "regional-old", activeRegionalRecipients[0].Login)

	activeCentralAdmins, err := repo.CountActiveCentralAdmins(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, activeCentralAdmins)
}

func mustAccountRepository(t *testing.T, repo *Repository) accountRepository {
	t.Helper()

	accountRepo, ok := any(repo).(accountRepository)
	require.True(t, ok, "Repository must implement account-management repository methods")
	return accountRepo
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
