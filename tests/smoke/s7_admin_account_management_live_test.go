package smoke

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/demo"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

func TestS7AdminAccountManagementSmoke(t *testing.T) {
	ctx := smokeDBContext(t)
	db, seeded := mustPrepareS7SmokeDB(t, ctx)
	handler := mustNewS7LiveSmokeHandler(t, db)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	client := server.Client()
	client.Jar = jar

	mustLoginAndLand(t, client, server.URL, "central_admin_demo", "central-demo-pass", "/central/")

	body := mustCreateAccountAndReturnBody(t, client, server.URL, "/central/accounts/new/central", url.Values{
		"login":      {"central_admin_s7_manual"},
		"password":   {"central-pass-s7"},
		"vk_peer_id": {"555001"},
	}, "/central/accounts", "created=central")
	require.Contains(t, body, "Аккаунт центрального администратора создан.")
	require.Contains(t, body, "central_admin_s7_manual")

	requirePersistedAccount(t, ctx, db, "central_admin_s7_manual", access.RoleCentralAdmin, seeded.CentralHQID)

	mustLogout(t, client, server.URL)
	mustLoginAndLand(t, client, server.URL, "central_admin_s7_manual", "central-pass-s7", "/central/")
	mustLogout(t, client, server.URL)
	mustLoginAndLand(t, client, server.URL, "central_admin_demo", "central-demo-pass", "/central/")

	body = mustGetBody(t, client, server.URL+"/central/accounts")
	require.Contains(t, body, "central_admin_s7_manual")

	body = mustCreateAccountAndReturnBody(t, client, server.URL, "/central/accounts/new/regional", url.Values{
		"login":           {"regional_admin_s7_manual"},
		"password":        {"regional-pass-s7"},
		"headquarters_id": {fmt.Sprintf("%d", seeded.RegionalHQID)},
	}, "/central/accounts", "created=regional")
	require.Contains(t, body, "Аккаунт регионального администратора создан.")
	require.Contains(t, body, "regional_admin_s7_manual")

	requirePersistedAccount(t, ctx, db, "regional_admin_s7_manual", access.RoleRegionalAdmin, seeded.RegionalHQID)

	mustLogout(t, client, server.URL)
	mustLoginAndLand(t, client, server.URL, "regional_admin_s7_manual", "regional-pass-s7", "/regional/")
	mustLogout(t, client, server.URL)
	mustLoginAndLand(t, client, server.URL, "central_admin_demo", "central-demo-pass", "/central/")

	body = mustGetBody(t, client, server.URL+"/central/accounts")
	require.Contains(t, body, "central_admin_s7_manual")
	require.Contains(t, body, "regional_admin_s7_manual")
}

func mustNewS7LiveSmokeHandler(t *testing.T, db *sql.DB) http.Handler {
	t.Helper()

	accessRepo := access.NewRepository(db)
	accessService := access.NewService(accessRepo)
	headquartersManager := reference.NewHeadquartersService(reference.NewSQLHeadquartersRepository(db))

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger:                slog.New(slog.NewTextHandler(io.Discard, nil)),
		Authenticator:         accessService,
		SessionManager:        access.NewSessionManager(),
		CentralStock:          stubCentralStockService{},
		IntakeService:         stubIntakeService{},
		CategoryCatalog:       stubCategoryCatalog{},
		RegionalHQs:           headquartersManager,
		HeadquartersManager:   headquartersManager,
		AccountManager:        accessService,
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     noopRegionalShipmentService{},
		RegionalStock:         noopRegionalStockService{},
		RegionalDistribution:  noopRegionalDistributionService{},
		RegionalThresholds:    noopRegionalThresholdService{},
		RegionalReplenishment: noopRegionalReplenishmentService{},
	})
	require.NoError(t, err)

	return handler
}

func smokeDBContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func mustPrepareS7SmokeDB(t *testing.T, ctx context.Context) (*sql.DB, demo.SeedResult) {
	t.Helper()

	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = demo.DefaultDatabaseDSN()
	}

	adminDB, err := demo.OpenDatabase(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = adminDB.Close()
	})

	schemaName := smokeTestSchemaName(t.Name())
	_, err = adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	db, err := demo.OpenDatabase(ctx, smokeTestDSNWithSearchPath(t, dsn, schemaName))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})

	require.NoError(t, demo.RunMigrations(ctx, db))

	pkg, err := demo.PackageForSlice("s7")
	require.NoError(t, err)

	seeded, err := demo.SeedPackage(ctx, db, pkg)
	require.NoError(t, err)

	return db, seeded
}

func smokeTestDSNWithSearchPath(t *testing.T, rawDSN, schemaName string) string {
	t.Helper()

	parsed, err := url.Parse(rawDSN)
	require.NoError(t, err)

	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func smokeTestSchemaName(testName string) string {
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	return strings.ToLower(fmt.Sprintf("smoke_%d_%s", time.Now().UnixNano(), replacer.Replace(testName)))
}

func mustLoginAndLand(t *testing.T, client *http.Client, baseURL, login, password, wantPath string) {
	t.Helper()

	response, err := client.PostForm(baseURL+"/login", url.Values{
		"login":    {login},
		"password": {password},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = response.Body.Close()
	})

	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, wantPath, response.Request.URL.Path)
}

func mustLogout(t *testing.T, client *http.Client, baseURL string) {
	t.Helper()

	request, err := http.NewRequest(http.MethodPost, baseURL+"/logout", nil)
	require.NoError(t, err)

	response, err := client.Do(request)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = response.Body.Close()
	})

	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "/login", response.Request.URL.Path)
}

func mustCreateAccountAndReturnBody(t *testing.T, client *http.Client, baseURL, path string, form url.Values, wantPath, wantQuery string) string {
	t.Helper()

	response, err := client.PostForm(baseURL+path, form)
	require.NoError(t, err)
	defer func() {
		_ = response.Body.Close()
	}()

	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, wantPath, response.Request.URL.Path)
	require.Equal(t, wantQuery, response.Request.URL.RawQuery)

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return string(body)
}

func mustGetBody(t *testing.T, client *http.Client, target string) string {
	t.Helper()

	response, err := client.Get(target)
	require.NoError(t, err)
	defer func() {
		_ = response.Body.Close()
	}()

	require.Equal(t, http.StatusOK, response.StatusCode)

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return string(body)
}

func requirePersistedAccount(t *testing.T, ctx context.Context, db *sql.DB, login string, wantRole access.Role, wantHeadquartersID int64) {
	t.Helper()

	var (
		role           access.Role
		headquartersID int64
		isActive       bool
	)

	err := db.QueryRowContext(ctx, `
SELECT role, headquarters_id, is_active
FROM user_account
WHERE login = $1
`, login).Scan(&role, &headquartersID, &isActive)
	require.NoError(t, err)
	require.Equal(t, wantRole, role)
	require.Equal(t, wantHeadquartersID, headquartersID)
	require.True(t, isActive)
}
