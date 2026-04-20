package inventory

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

	_ "github.com/jackc/pgx/v5/stdlib"
)

type fakeLedgerRepository struct {
	rows []CentralStockRow
	err  error
}

func (f *fakeLedgerRepository) ListCentralStock(_ context.Context, headquartersID int64) ([]CentralStockRow, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]CentralStockRow(nil), f.rows...), nil
}

func TestServiceCentralStockReturnsDerivedRowsFromLedger(t *testing.T) {
	repo := &fakeLedgerRepository{
		rows: []CentralStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 25},
			{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottles", Quantity: 10},
		},
	}
	service := NewService(repo)

	rows, err := service.CentralStock(context.Background(), 1)
	if err != nil {
		t.Fatalf("CentralStock() error = %v, want nil", err)
	}
	if len(rows) != 2 {
		t.Fatalf("CentralStock() rows = %d, want 2", len(rows))
	}
	if rows[0].CategoryName != "Rice" {
		t.Fatalf("CentralStock() first category = %q, want %q", rows[0].CategoryName, "Rice")
	}
	if rows[0].UnitOfMeasure != "kg" {
		t.Fatalf("CentralStock() first unit = %q, want %q", rows[0].UnitOfMeasure, "kg")
	}
	if rows[0].Quantity != 25 {
		t.Fatalf("CentralStock() first quantity = %d, want %d", rows[0].Quantity, 25)
	}
}

func TestServiceCentralStockRejectsMissingHeadquartersID(t *testing.T) {
	service := NewService(&fakeLedgerRepository{})

	_, err := service.CentralStock(context.Background(), 0)
	if err == nil {
		t.Fatal("CentralStock() error = nil, want validation error")
	}
}

func TestSQLLedgerRepositorySubtractsShipmentMovementFromCentralStock(t *testing.T) {
	db := mustPrepareInventoryTestDB(t)
	ctx := inventoryTestContext(t)

	centralHQID := insertInventoryHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertInventoryHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	actorUserID := insertInventoryUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	categoryID := insertInventoryCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertInventoryIntake(t, ctx, db, centralHQID, actorUserID)
	intakeLineID := insertInventoryIntakeLine(t, ctx, db, intakeID, categoryID, 25)
	insertInventoryMovementEntry(t, ctx, db, centralHQID, categoryID, actorUserID, 25, intakeLineID)

	shipmentID := insertInventoryShipment(t, ctx, db, centralHQID, regionalHQID, actorUserID)
	shipmentLineID := insertInventoryShipmentLine(t, ctx, db, shipmentID, categoryID, 10)
	insertInventoryShipmentMovementEntry(t, ctx, db, centralHQID, categoryID, actorUserID, -10, shipmentLineID)

	rows, err := NewSQLLedgerRepository(db).ListCentralStock(ctx, centralHQID)
	if err != nil {
		t.Fatalf("ListCentralStock() error = %v, want nil", err)
	}
	if len(rows) != 1 {
		t.Fatalf("ListCentralStock() rows = %d, want 1", len(rows))
	}
	if rows[0].Quantity != 15 {
		t.Fatalf("ListCentralStock() quantity = %d, want 15", rows[0].Quantity)
	}
}

func TestSQLLedgerRepositoryAddsReceiptMovementToRegionalStockWithoutReturningShortageToCentral(t *testing.T) {
	db := mustPrepareInventoryTestDB(t)
	ctx := inventoryTestContext(t)

	centralHQID := insertInventoryHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertInventoryHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	centralUserID := insertInventoryUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	regionalUserID := insertInventoryUserAccount(t, ctx, db, "regional-admin", "regional_admin", regionalHQID)
	categoryID := insertInventoryCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertInventoryIntake(t, ctx, db, centralHQID, centralUserID)
	intakeLineID := insertInventoryIntakeLine(t, ctx, db, intakeID, categoryID, 25)
	insertInventoryMovementEntry(t, ctx, db, centralHQID, categoryID, centralUserID, 25, intakeLineID)

	shipmentID := insertInventoryShipment(t, ctx, db, centralHQID, regionalHQID, centralUserID)
	shipmentLineID := insertInventoryShipmentLine(t, ctx, db, shipmentID, categoryID, 10)
	insertInventoryShipmentMovementEntry(t, ctx, db, centralHQID, categoryID, centralUserID, -10, shipmentLineID)

	receptionID := insertInventoryShipmentReception(t, ctx, db, shipmentID, regionalHQID, regionalUserID)
	receptionLineID := insertInventoryShipmentReceptionLine(t, ctx, db, receptionID, shipmentLineID, 6)
	insertInventoryShipmentReceptionMovementEntry(t, ctx, db, regionalHQID, categoryID, regionalUserID, 6, receptionLineID)

	centralRows, err := NewSQLLedgerRepository(db).ListCentralStock(ctx, centralHQID)
	if err != nil {
		t.Fatalf("ListCentralStock() central error = %v, want nil", err)
	}
	if len(centralRows) != 1 || centralRows[0].Quantity != 15 {
		t.Fatalf("central stock rows = %+v, want quantity 15", centralRows)
	}

	regionalRows, err := NewSQLLedgerRepository(db).ListCentralStock(ctx, regionalHQID)
	if err != nil {
		t.Fatalf("ListCentralStock() regional error = %v, want nil", err)
	}
	if len(regionalRows) != 1 || regionalRows[0].Quantity != 6 {
		t.Fatalf("regional stock rows = %+v, want quantity 6", regionalRows)
	}
}

func TestSQLLedgerRepositorySubtractsDistributionMovementFromRegionalStock(t *testing.T) {
	db := mustPrepareInventoryTestDB(t)
	ctx := inventoryTestContext(t)

	centralHQID := insertInventoryHeadquarters(t, ctx, db, "Central HQ", "central-hq", "central")
	regionalHQID := insertInventoryHeadquarters(t, ctx, db, "Regional HQ", "regional-hq", "regional")
	centralUserID := insertInventoryUserAccount(t, ctx, db, "central-admin", "central_admin", centralHQID)
	regionalUserID := insertInventoryUserAccount(t, ctx, db, "regional-admin", "regional_admin", regionalHQID)
	categoryID := insertInventoryCategory(t, ctx, db, "Rice", "kg")
	intakeID := insertInventoryIntake(t, ctx, db, centralHQID, centralUserID)
	intakeLineID := insertInventoryIntakeLine(t, ctx, db, intakeID, categoryID, 25)
	insertInventoryMovementEntry(t, ctx, db, centralHQID, categoryID, centralUserID, 25, intakeLineID)

	shipmentID := insertInventoryShipment(t, ctx, db, centralHQID, regionalHQID, centralUserID)
	shipmentLineID := insertInventoryShipmentLine(t, ctx, db, shipmentID, categoryID, 10)
	insertInventoryShipmentMovementEntry(t, ctx, db, centralHQID, categoryID, centralUserID, -10, shipmentLineID)

	receptionID := insertInventoryShipmentReception(t, ctx, db, shipmentID, regionalHQID, regionalUserID)
	receptionLineID := insertInventoryShipmentReceptionLine(t, ctx, db, receptionID, shipmentLineID, 10)
	insertInventoryShipmentReceptionMovementEntry(t, ctx, db, regionalHQID, categoryID, regionalUserID, 10, receptionLineID)

	distributionID := insertInventoryDistribution(t, ctx, db, regionalHQID, regionalUserID)
	distributionLineID := insertInventoryDistributionLine(t, ctx, db, distributionID, categoryID, 4)
	insertInventoryDistributionMovementEntry(t, ctx, db, regionalHQID, categoryID, regionalUserID, -4, distributionLineID)

	rows, err := NewSQLLedgerRepository(db).ListCentralStock(ctx, regionalHQID)
	if err != nil {
		t.Fatalf("ListCentralStock() error = %v, want nil", err)
	}
	if len(rows) != 1 {
		t.Fatalf("ListCentralStock() rows = %d, want 1", len(rows))
	}
	if rows[0].Quantity != 6 {
		t.Fatalf("ListCentralStock() quantity = %d, want 6", rows[0].Quantity)
	}
}

const defaultInventoryTestDSN = "postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable"

func mustPrepareInventoryTestDB(t *testing.T) *sql.DB {
	t.Helper()

	ctx := inventoryTestContext(t)
	dsn := os.Getenv("AAS_TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = defaultInventoryTestDSN
	}

	adminDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open() admin db: %v", err)
	}
	t.Cleanup(func() {
		_ = adminDB.Close()
	})

	if err := adminDB.PingContext(ctx); err != nil {
		t.Fatalf("PingContext() admin db: %v", err)
	}

	schemaName := inventoryTestSchemaName(t.Name())
	if _, err := adminDB.ExecContext(ctx, `CREATE SCHEMA `+schemaName); err != nil {
		t.Fatalf("create schema %q: %v", schemaName, err)
	}
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+schemaName+` CASCADE`)
	})

	dsn = inventoryTestDSNWithSearchPath(t, dsn, schemaName)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open(): %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("PingContext(): %v", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("goose.SetDialect(): %v", err)
	}
	if err := goose.UpContext(ctx, db, inventoryMigrationsDir()); err != nil {
		t.Fatalf("goose.UpContext(): %v", err)
	}

	return db
}

func inventoryTestContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func inventoryMigrationsDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "db/migrations"
	}

	return filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations")
}

func inventoryTestDSNWithSearchPath(t *testing.T, rawDSN, schemaName string) string {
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

func inventoryTestSchemaName(testName string) string {
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	safeName := strings.ToLower(replacer.Replace(testName))
	return fmt.Sprintf("inventory_%d_%s", time.Now().UnixNano(), safeName)
}

func insertInventoryHeadquarters(t *testing.T, ctx context.Context, db *sql.DB, name, code, kind string) int64 {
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

func insertInventoryUserAccount(t *testing.T, ctx context.Context, db *sql.DB, login, role string, headquartersID int64) int64 {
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

func insertInventoryCategory(t *testing.T, ctx context.Context, db *sql.DB, name, unit string) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO category (name, unit_of_measure)
VALUES ($1, $2)
RETURNING id
`, name, unit).Scan(&id)
	if err != nil {
		t.Fatalf("insert category: %v", err)
	}

	return id
}

func insertInventoryIntake(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, actorUserID int64) int64 {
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

func insertInventoryIntakeLine(t *testing.T, ctx context.Context, db *sql.DB, intakeID, categoryID, quantity int64) int64 {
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

func insertInventoryMovementEntry(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, categoryID, actorUserID, quantityDelta, intakeLineID int64) int64 {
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
		t.Fatalf("insert intake movement_entry: %v", err)
	}

	return id
}

func insertInventoryShipment(t *testing.T, ctx context.Context, db *sql.DB, originHeadquartersID, destinationHeadquartersID, actorUserID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO shipment (origin_headquarters_id, destination_headquarters_id, actor_user_id, status, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`, originHeadquartersID, destinationHeadquartersID, actorUserID, "pending", time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment: %v", err)
	}

	return id
}

func insertInventoryShipmentReception(t *testing.T, ctx context.Context, db *sql.DB, shipmentID, headquartersID, actorUserID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO shipment_reception (shipment_id, headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3, $4)
RETURNING id
`, shipmentID, headquartersID, actorUserID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment_reception: %v", err)
	}

	return id
}

func insertInventoryShipmentReceptionLine(t *testing.T, ctx context.Context, db *sql.DB, shipmentReceptionID, shipmentLineID, actualQuantity int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO shipment_reception_line (shipment_reception_id, shipment_line_id, actual_quantity)
VALUES ($1, $2, $3)
RETURNING id
`, shipmentReceptionID, shipmentLineID, actualQuantity).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment_reception_line: %v", err)
	}

	return id
}

func insertInventoryShipmentReceptionMovementEntry(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, categoryID, actorUserID, quantityDelta, shipmentReceptionLineID int64) int64 {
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
VALUES ($1, $2, $3, $4, NULL, NULL, $5, NULL, $6)
RETURNING id
`, headquartersID, categoryID, actorUserID, quantityDelta, shipmentReceptionLineID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment reception movement_entry: %v", err)
	}

	return id
}

func insertInventoryShipmentLine(t *testing.T, ctx context.Context, db *sql.DB, shipmentID, categoryID, quantity int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO shipment_line (shipment_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`, shipmentID, categoryID, quantity).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment_line: %v", err)
	}

	return id
}

func insertInventoryShipmentMovementEntry(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, categoryID, actorUserID, quantityDelta, shipmentLineID int64) int64 {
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
VALUES ($1, $2, $3, $4, NULL, $5, NULL, NULL, $6)
RETURNING id
`, headquartersID, categoryID, actorUserID, quantityDelta, shipmentLineID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert shipment movement_entry: %v", err)
	}

	return id
}

func insertInventoryDistribution(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, actorUserID int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO distribution (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`, headquartersID, actorUserID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert distribution: %v", err)
	}

	return id
}

func insertInventoryDistributionLine(t *testing.T, ctx context.Context, db *sql.DB, distributionID, categoryID, quantity int64) int64 {
	t.Helper()

	var id int64
	err := db.QueryRowContext(ctx, `
INSERT INTO distribution_line (distribution_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`, distributionID, categoryID, quantity).Scan(&id)
	if err != nil {
		t.Fatalf("insert distribution_line: %v", err)
	}

	return id
}

func insertInventoryDistributionMovementEntry(t *testing.T, ctx context.Context, db *sql.DB, headquartersID, categoryID, actorUserID, quantityDelta, distributionLineID int64) int64 {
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
VALUES ($1, $2, $3, $4, NULL, NULL, NULL, $5, $6)
RETURNING id
`, headquartersID, categoryID, actorUserID, quantityDelta, distributionLineID, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("insert distribution movement_entry: %v", err)
	}

	return id
}
