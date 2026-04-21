package platform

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

	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
)

const defaultSchemaTestDSN = "postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable"

func TestSchemaRejectsRegionalAdminAssignedToCentralHeadquarters(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")

	_, err := db.ExecContext(ctx, `
INSERT INTO user_account (login, password_hash, role, headquarters_id)
VALUES ($1, $2, $3, $4)
`, "regional-at-central", "hash", "regional_admin", centralHQID)
	if err == nil {
		t.Fatal("insert regional_admin at central headquarters error = nil, want constraint rejection")
	}
}

func TestSchemaRejectsCentralAdminAssignedToRegionalHeadquarters(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")

	_, err := db.ExecContext(ctx, `
INSERT INTO user_account (login, password_hash, role, headquarters_id)
VALUES ($1, $2, $3, $4)
`, "central-at-regional", "hash", "central_admin", regionalHQID)
	if err == nil {
		t.Fatal("insert central_admin at regional headquarters error = nil, want constraint rejection")
	}
}

func TestSchemaRejectsIntakeRecordedAtRegionalHeadquarters(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	actorUserID := insertUserAccount(t, ctx, db, "regional-admin", "regional_admin", regionalHQID)

	_, err := db.ExecContext(ctx, `
INSERT INTO intake (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
`, regionalHQID, actorUserID, time.Now().UTC())
	if err == nil {
		t.Fatal("insert intake at regional headquarters error = nil, want central-only rejection")
	}
}

func TestSchemaRejectsIntakeActorOutsideCentralScope(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	actorUserID := insertUserAccount(t, ctx, db, "regional-admin", "regional_admin", regionalHQID)

	_, err := db.ExecContext(ctx, `
INSERT INTO intake (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
`, centralHQID, actorUserID, time.Now().UTC())
	if err == nil {
		t.Fatal("insert intake with regional actor at central headquarters error = nil, want scope rejection")
	}
}

func TestSchemaMovementEntryRequiresExactlyOneSourceLine(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	actorUserID := insertUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertIntake(t, ctx, db, centralHQID, actorUserID)
	firstLineID := insertIntakeLine(t, ctx, db, intakeID, categoryID, 10)
	insertIntakeLine(t, ctx, db, intakeID, categoryID, 5)
	shipmentLineID := insertShipmentLineStub(t, ctx, db, centralHQID, actorUserID, categoryID)

	if _, err := db.ExecContext(ctx, `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, $4, $5, NULL, NULL, NULL, $6)
`, centralHQID, categoryID, actorUserID, 10, firstLineID, time.Now().UTC()); err != nil {
		t.Fatalf("insert valid movement_entry with one source line error = %v, want nil", err)
	}

	if _, err := db.ExecContext(ctx, `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, $4, NULL, NULL, NULL, NULL, $5)
`, centralHQID, categoryID, actorUserID, 5, time.Now().UTC()); err == nil {
		t.Fatal("insert movement_entry with no source line error = nil, want rejection")
	}

	if _, err := db.ExecContext(ctx, `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, $4, $5, $6, NULL, NULL, $7)
`, centralHQID, categoryID, actorUserID, 5, firstLineID, shipmentLineID, time.Now().UTC()); err == nil {
		t.Fatal("insert movement_entry with multiple source lines error = nil, want rejection")
	}
}

func TestSchemaRejectsZeroQuantityDeltaAndMakesLedgerAppendOnly(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	actorUserID := insertUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertIntake(t, ctx, db, centralHQID, actorUserID)
	firstLineID := insertIntakeLine(t, ctx, db, intakeID, categoryID, 10)
	secondLineID := insertIntakeLine(t, ctx, db, intakeID, categoryID, 3)

	movementEntryID := insertMovementEntry(t, ctx, db, centralHQID, categoryID, actorUserID, 10, firstLineID)

	if _, err := db.ExecContext(ctx, `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, 0, $4, NULL, NULL, NULL, $5)
`, centralHQID, categoryID, actorUserID, secondLineID, time.Now().UTC()); err == nil {
		t.Fatal("insert movement_entry with zero quantity_delta error = nil, want rejection")
	}

	if _, err := db.ExecContext(ctx, `
UPDATE movement_entry
SET quantity_delta = 9
WHERE id = $1
`, movementEntryID); err == nil {
		t.Fatal("update movement_entry error = nil, want append-only rejection")
	}

	if _, err := db.ExecContext(ctx, `
DELETE FROM movement_entry
WHERE id = $1
`, movementEntryID); err == nil {
		t.Fatal("delete movement_entry error = nil, want append-only rejection")
	}
}

func TestSchemaRejectsCategoryUnitMutation(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	categoryID := insertCategory(t, ctx, db, "Rice", "kg")

	if _, err := db.ExecContext(ctx, `
UPDATE category
SET unit_of_measure = 'boxes'
WHERE id = $1
`, categoryID); err == nil {
		t.Fatal("update category unit_of_measure error = nil, want immutability rejection")
	}
}

func TestSchemaAllowsDuplicateCategoryLinesAndDerivesStock(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	actorUserID := insertUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertIntake(t, ctx, db, centralHQID, actorUserID)
	firstLineID := insertIntakeLine(t, ctx, db, intakeID, categoryID, 10)
	secondLineID := insertIntakeLine(t, ctx, db, intakeID, categoryID, 15)

	insertMovementEntry(t, ctx, db, centralHQID, categoryID, actorUserID, 10, firstLineID)
	insertMovementEntry(t, ctx, db, centralHQID, categoryID, actorUserID, 15, secondLineID)

	var linkedRows int
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM movement_entry
WHERE intake_line_id IS NOT NULL
`).Scan(&linkedRows); err != nil {
		t.Fatalf("count linked ledger rows error = %v, want nil", err)
	}
	if linkedRows != 2 {
		t.Fatalf("linked ledger rows = %d, want 2", linkedRows)
	}

	rows, err := inventory.NewSQLLedgerRepository(db).ListCentralStock(ctx, centralHQID)
	if err != nil {
		t.Fatalf("ListCentralStock() error = %v, want nil", err)
	}
	if len(rows) != 1 {
		t.Fatalf("ListCentralStock() rows = %d, want 1", len(rows))
	}
	if rows[0].Quantity != 25 {
		t.Fatalf("ListCentralStock() quantity = %d, want 25", rows[0].Quantity)
	}
}

func TestSchemaRejectsDistributionRecordedAtCentralHeadquarters(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	actorUserID := insertUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)

	_, err := db.ExecContext(ctx, `
INSERT INTO distribution (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
`, centralHQID, actorUserID, time.Now().UTC())
	if err == nil || !strings.Contains(err.Error(), "regional headquarters") {
		t.Fatalf("insert distribution at central headquarters error = %v, want regional-only rejection", err)
	}
}

func TestSchemaRejectsDistributionActorOutsideRegionalScope(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	otherRegionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ 2", "regional-hq-2", "regional")
	actorUserID := insertUserAccount(t, ctx, db, "regional-admin-other", "regional_admin", otherRegionalHQID)

	_, err := db.ExecContext(ctx, `
INSERT INTO distribution (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
`, regionalHQID, actorUserID, time.Now().UTC())
	if err == nil || !strings.Contains(err.Error(), "same regional headquarters") {
		t.Fatalf("insert distribution with out-of-scope regional actor error = %v, want scope rejection", err)
	}
}

func TestSchemaRejectsDistributionLineWithNonPositiveQuantity(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	actorUserID := insertUserAccount(t, ctx, db, "regional-admin", "regional_admin", regionalHQID)
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")

	var distributionID int64
	err := db.QueryRowContext(ctx, `
INSERT INTO distribution (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`, regionalHQID, actorUserID, time.Now().UTC()).Scan(&distributionID)
	if err != nil {
		t.Fatalf("insert distribution: %v", err)
	}

	_, err = db.ExecContext(ctx, `
INSERT INTO distribution_line (distribution_id, category_id, quantity)
VALUES ($1, $2, $3)
`, distributionID, categoryID, 0)
	if err == nil {
		t.Fatal("insert distribution_line quantity=0 error = nil, want rejection")
	}
}

func TestSchemaRejectsLowStockThresholdForCentralHeadquarters(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	centralHQID := insertHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")

	_, err := db.ExecContext(ctx, `
INSERT INTO low_stock_threshold (headquarters_id, category_id, quantity)
VALUES ($1, $2, $3)
`, centralHQID, categoryID, 5)
	if err == nil || !strings.Contains(err.Error(), "regional headquarters") {
		t.Fatalf("insert low_stock_threshold at central headquarters error = %v, want regional-only rejection", err)
	}
}

func TestSchemaRejectsNegativeLowStockThreshold(t *testing.T) {
	db := mustPrepareSchemaTestDB(t)
	ctx := testContext(t)

	regionalHQID := insertHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	categoryID := insertCategory(t, ctx, db, "Rice", "kg")

	_, err := db.ExecContext(ctx, `
INSERT INTO low_stock_threshold (headquarters_id, category_id, quantity)
VALUES ($1, $2, $3)
`, regionalHQID, categoryID, -1)
	if err == nil || strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("insert low_stock_threshold quantity<0 error = %v, want rejection", err)
	}
}

func mustPrepareSchemaTestDB(t *testing.T) *sql.DB {
	t.Helper()

	ctx := testContext(t)
	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = defaultSchemaTestDSN
	}

	adminDB, err := openDatabase(ctx, dsn)
	if err != nil {
		t.Fatalf("open schema admin database: %v", err)
	}
	t.Cleanup(func() {
		_ = adminDB.Close()
	})

	schemaName := schemaTestSchemaName(t.Name())
	if _, err := adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName); err != nil {
		t.Fatalf("create schema %q: %v", schemaName, err)
	}
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	db, err := openDatabase(ctx, schemaTestDSNWithSearchPath(t, dsn, schemaName))
	if err != nil {
		t.Fatalf("open schema test database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	runTestMigrations(t, ctx, db)

	return db
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func runTestMigrations(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if err := goose.UpContext(ctx, db, testMigrationsDir(t)); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
}

func testMigrationsDir(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller() failed")
	}

	return filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations")
}

func schemaTestDSNWithSearchPath(t *testing.T, rawDSN, schemaName string) string {
	t.Helper()

	parsed, err := url.Parse(rawDSN)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", rawDSN, err)
	}

	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func schemaTestSchemaName(testName string) string {
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	safeName := strings.ToLower(replacer.Replace(testName))
	return fmt.Sprintf("platform_%d_%s", time.Now().UnixNano(), safeName)
}

func insertHeadquarters(t *testing.T, ctx context.Context, db *sql.DB, name, code, kind string) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO headquarters (name, code, kind)
VALUES ($1, $2, $3)
RETURNING id
`, name, code, kind).Scan(&id)
	if err != nil {
		t.Fatalf("insert headquarters: %v", err)
	}

	return id
}

func insertUserAccount(t *testing.T, ctx context.Context, db *sql.DB, login, role string, headquartersID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO user_account (login, password_hash, role, headquarters_id)
VALUES ($1, $2, $3, $4)
RETURNING id
`, login, "hash", role, headquartersID).Scan(&id)
	if err != nil {
		t.Fatalf("insert user_account: %v", err)
	}

	return id
}

func insertCategory(t *testing.T, ctx context.Context, db *sql.DB, name, unitOfMeasure string) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO category (name, unit_of_measure)
VALUES ($1, $2)
RETURNING id
`, name, unitOfMeasure).Scan(&id)
	if err != nil {
		t.Fatalf("insert category: %v", err)
	}

	return id
}

func insertIntake(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, actorUserID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO intake (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`, headquartersID, actorUserID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert intake: %v", err)
	}

	return id
}

func insertIntakeLine(t *testing.T, ctx context.Context, db *sql.DB, intakeID, categoryID, quantity int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO intake_line (intake_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`, intakeID, categoryID, quantity).Scan(&id)
	if err != nil {
		t.Fatalf("insert intake_line: %v", err)
	}

	return id
}

func insertMovementEntry(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, categoryID, actorUserID, quantityDelta, intakeLineID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO movement_entry (
    headquarters_id,
    category_id,
    actor_user_id,
    quantity_delta,
    intake_line_id,
    shipment_line_id,
    shipment_reception_line_id,
    distribution_line_id,
    created_at
)
VALUES ($1, $2, $3, $4, $5, NULL, NULL, NULL, $6)
RETURNING id
`, headquartersID, categoryID, actorUserID, quantityDelta, intakeLineID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert movement_entry: %v", err)
	}

	return id
}

func insertShipmentLineStub(t *testing.T, ctx context.Context, db *sql.DB, originHeadquartersID, actorUserID, categoryID int64) int64 {
	t.Helper()

	destinationHeadquartersID := insertHeadquarters(t, ctx, db, "Regional HQ For Shipment", "regional-hq-for-shipment", "regional")

	var shipmentID int64
	err := db.QueryRowContext(ctx, `
INSERT INTO shipment (origin_headquarters_id, destination_headquarters_id, actor_user_id, status, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`, originHeadquartersID, destinationHeadquartersID, actorUserID, "pending", time.Now().UTC()).Scan(&shipmentID)
	if err != nil {
		t.Fatalf("insert shipment stub: %v", err)
	}

	var id int64
	err = db.QueryRowContext(ctx, `
INSERT INTO shipment_line (shipment_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`, shipmentID, categoryID, 5).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment_line stub: %v", err)
	}

	return id
}
