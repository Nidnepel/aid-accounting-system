package demo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const defaultDemoDatabaseDSN = "postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable"

type SeedResult struct {
	Package        Package
	CentralHQID    int64
	RegionalHQID   int64
	CentralUserID  int64
	RegionalUserID int64
}

type pendingShipmentSeedLine struct {
	categoryName string
	quantity     int64
}

func OpenDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func DefaultDatabaseDSN() string {
	return defaultDemoDatabaseDSN
}

func ResetSchema(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`DROP SCHEMA IF EXISTS public CASCADE`,
		`CREATE SCHEMA public`,
	}

	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("reset schema with %q: %w", statement, err)
		}
	}

	return nil
}

func RunMigrations(ctx context.Context, db *sql.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	if err := goose.UpContext(ctx, db, migrationsDir()); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

func SeedPackage(ctx context.Context, db *sql.DB, pkg Package) (SeedResult, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return SeedResult{}, fmt.Errorf("begin seed transaction: %w", err)
	}

	result, err := seedPackage(ctx, tx, pkg)
	if err != nil {
		_ = tx.Rollback()
		return SeedResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return SeedResult{}, fmt.Errorf("commit seed transaction: %w", err)
	}

	return result, nil
}

func seedPackage(ctx context.Context, tx *sql.Tx, pkg Package) (SeedResult, error) {
	centralHQID, err := upsertHeadquarters(ctx, tx, "Central HQ", "central-hq", "central")
	if err != nil {
		return SeedResult{}, err
	}

	regionalHQID, err := upsertHeadquarters(ctx, tx, "Regional HQ 1", "regional-hq-1", "regional")
	if err != nil {
		return SeedResult{}, err
	}

	centralUserID, err := upsertUserAccount(ctx, tx, pkg.Accounts[0], centralHQID)
	if err != nil {
		return SeedResult{}, err
	}

	regionalUserID, err := upsertUserAccount(ctx, tx, pkg.Accounts[1], regionalHQID)
	if err != nil {
		return SeedResult{}, err
	}

	categoryIDs := make(map[string]int64, len(pkg.Categories))
	for _, category := range pkg.Categories {
		id, err := upsertCategory(ctx, tx, category)
		if err != nil {
			return SeedResult{}, err
		}
		categoryIDs[category.Name] = id
	}

	if len(pkg.StockSeeds) > 0 {
		if err := seedCentralStock(ctx, tx, centralHQID, centralUserID, pkg.StockSeeds, categoryIDs); err != nil {
			return SeedResult{}, err
		}
	}
	if len(pkg.RegionalStockSeeds) > 0 {
		if err := seedRegionalStock(ctx, tx, centralHQID, regionalHQID, centralUserID, regionalUserID, pkg.RegionalStockSeeds, categoryIDs); err != nil {
			return SeedResult{}, err
		}
	}
	if pkg.Slice == SliceS3 {
		if err := seedS3PendingShipments(ctx, tx, centralHQID, regionalHQID, centralUserID, categoryIDs); err != nil {
			return SeedResult{}, err
		}
	}

	return SeedResult{
		Package:        pkg,
		CentralHQID:    centralHQID,
		RegionalHQID:   regionalHQID,
		CentralUserID:  centralUserID,
		RegionalUserID: regionalUserID,
	}, nil
}

func seedCentralStock(ctx context.Context, tx *sql.Tx, headquartersID, actorUserID int64, stocks []StockSeed, categoryIDs map[string]int64) error {
	const intakeQuery = `
INSERT INTO intake (headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id
`

	var intakeID int64
	createdAt := time.Now().UTC()
	if err := tx.QueryRowContext(ctx, intakeQuery, headquartersID, actorUserID, createdAt).Scan(&intakeID); err != nil {
		return fmt.Errorf("seed intake for central stock: %w", err)
	}

	const intakeLineQuery = `
INSERT INTO intake_line (intake_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`
	const movementQuery = `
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
`

	for _, stock := range stocks {
		categoryID, ok := categoryIDs[stock.CategoryName]
		if !ok {
			return fmt.Errorf("seed stock category %q not found", stock.CategoryName)
		}

		var intakeLineID int64
		if err := tx.QueryRowContext(ctx, intakeLineQuery, intakeID, categoryID, stock.Quantity).Scan(&intakeLineID); err != nil {
			return fmt.Errorf("seed intake line for %s: %w", stock.CategoryName, err)
		}

		if _, err := tx.ExecContext(ctx, movementQuery, headquartersID, categoryID, actorUserID, stock.Quantity, intakeLineID, createdAt); err != nil {
			return fmt.Errorf("seed movement entry for %s: %w", stock.CategoryName, err)
		}
	}

	return nil
}

func seedRegionalStock(
	ctx context.Context,
	tx *sql.Tx,
	centralHQID, regionalHQID, centralUserID, regionalUserID int64,
	stocks []StockSeed,
	categoryIDs map[string]int64,
) error {
	const shipmentQuery = `
INSERT INTO shipment (origin_headquarters_id, destination_headquarters_id, actor_user_id, status, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`
	const shipmentLineQuery = `
INSERT INTO shipment_line (shipment_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`
	const shipmentMovementQuery = `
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
`
	const receptionQuery = `
INSERT INTO shipment_reception (shipment_id, headquarters_id, actor_user_id, created_at)
VALUES ($1, $2, $3, $4)
RETURNING id
`
	const receptionLineQuery = `
INSERT INTO shipment_reception_line (shipment_reception_id, shipment_line_id, actual_quantity)
VALUES ($1, $2, $3)
RETURNING id
`
	const receptionMovementQuery = `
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
`

	shipmentCreatedAt := time.Now().UTC()
	shipmentID, err := queryID(ctx, tx, shipmentQuery, centralHQID, regionalHQID, centralUserID, "received", shipmentCreatedAt)
	if err != nil {
		return fmt.Errorf("seed received shipment for regional stock: %w", err)
	}

	type seededRegionalLine struct {
		categoryID     int64
		quantity       int64
		shipmentLineID int64
	}

	lines := make([]seededRegionalLine, 0, len(stocks))
	for _, stock := range stocks {
		categoryID, ok := categoryIDs[stock.CategoryName]
		if !ok {
			return fmt.Errorf("seed regional stock category %q not found", stock.CategoryName)
		}

		shipmentLineID, err := queryID(ctx, tx, shipmentLineQuery, shipmentID, categoryID, stock.Quantity)
		if err != nil {
			return fmt.Errorf("seed shipment line for regional stock %s: %w", stock.CategoryName, err)
		}
		if _, err := tx.ExecContext(ctx, shipmentMovementQuery, centralHQID, categoryID, centralUserID, -stock.Quantity, shipmentLineID, shipmentCreatedAt); err != nil {
			return fmt.Errorf("seed shipment movement for regional stock %s: %w", stock.CategoryName, err)
		}

		lines = append(lines, seededRegionalLine{
			categoryID:     categoryID,
			quantity:       stock.Quantity,
			shipmentLineID: shipmentLineID,
		})
	}

	receptionCreatedAt := shipmentCreatedAt.Add(time.Minute)
	receptionID, err := queryID(ctx, tx, receptionQuery, shipmentID, regionalHQID, regionalUserID, receptionCreatedAt)
	if err != nil {
		return fmt.Errorf("seed shipment reception for regional stock: %w", err)
	}

	for _, line := range lines {
		receptionLineID, err := queryID(ctx, tx, receptionLineQuery, receptionID, line.shipmentLineID, line.quantity)
		if err != nil {
			return fmt.Errorf("seed reception line for regional stock category %d: %w", line.categoryID, err)
		}
		if _, err := tx.ExecContext(ctx, receptionMovementQuery, regionalHQID, line.categoryID, regionalUserID, line.quantity, receptionLineID, receptionCreatedAt); err != nil {
			return fmt.Errorf("seed regional stock movement for category %d: %w", line.categoryID, err)
		}
	}

	return nil
}

func upsertHeadquarters(ctx context.Context, tx *sql.Tx, name, code, kind string) (int64, error) {
	const query = `
INSERT INTO headquarters (name, code, kind)
VALUES ($1, $2, $3)
ON CONFLICT (code) DO UPDATE
SET
    name = EXCLUDED.name,
    kind = EXCLUDED.kind
RETURNING id
`
	return queryID(ctx, tx, query, name, code, kind)
}

func upsertUserAccount(ctx context.Context, tx *sql.Tx, account Account, headquartersID int64) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(account.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("hash password for %s: %w", account.Login, err)
	}

	const queryWithVK = `
INSERT INTO user_account (login, password_hash, role, headquarters_id, vk_peer_id, is_active)
VALUES ($1, $2, $3, $4, $5, TRUE)
ON CONFLICT (login) DO UPDATE
SET
    password_hash = EXCLUDED.password_hash,
    role = EXCLUDED.role,
    headquarters_id = EXCLUDED.headquarters_id,
    vk_peer_id = EXCLUDED.vk_peer_id,
    is_active = TRUE
RETURNING id
`
	return queryID(ctx, tx, queryWithVK, account.Login, string(hash), account.Role, headquartersID, account.VKPeerID)
}

func upsertCategory(ctx context.Context, tx *sql.Tx, category Category) (int64, error) {
	const insertQuery = `
INSERT INTO category (name, unit_of_measure)
VALUES ($1, $2)
ON CONFLICT (name) DO NOTHING
RETURNING id
`

	id, err := queryID(ctx, tx, insertQuery, category.Name, category.UnitOfMeasure)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("upsert category %s: %w", category.Name, err)
	}

	const selectQuery = `
SELECT id
FROM category
WHERE name = $1
`
	id, err = queryID(ctx, tx, selectQuery, category.Name)
	if err != nil {
		return 0, fmt.Errorf("select existing category %s: %w", category.Name, err)
	}

	return id, nil
}

func queryID(ctx context.Context, tx *sql.Tx, query string, args ...any) (int64, error) {
	var id int64
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		return 0, err
	}

	return id, nil
}

func seedS3PendingShipments(
	ctx context.Context,
	tx *sql.Tx,
	centralHQID, regionalHQID, actorUserID int64,
	categoryIDs map[string]int64,
) error {
	type seedShipment struct {
		lines []pendingShipmentSeedLine
	}

	shipments := []seedShipment{
		{
			lines: []pendingShipmentSeedLine{
				{categoryName: "Rice", quantity: 12},
				{categoryName: "Water", quantity: 4},
			},
		},
		{
			lines: []pendingShipmentSeedLine{
				{categoryName: "Rice", quantity: 10},
				{categoryName: "Water", quantity: 6},
			},
		},
	}

	for _, shipment := range shipments {
		if err := seedPendingShipment(ctx, tx, centralHQID, regionalHQID, actorUserID, categoryIDs, shipment.lines); err != nil {
			return err
		}
	}

	return nil
}

func seedPendingShipment(
	ctx context.Context,
	tx *sql.Tx,
	centralHQID, regionalHQID, actorUserID int64,
	categoryIDs map[string]int64,
	lines []pendingShipmentSeedLine,
) error {
	const shipmentQuery = `
INSERT INTO shipment (origin_headquarters_id, destination_headquarters_id, actor_user_id, status, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`
	const shipmentLineQuery = `
INSERT INTO shipment_line (shipment_id, category_id, quantity)
VALUES ($1, $2, $3)
RETURNING id
`
	const movementQuery = `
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
`

	createdAt := time.Now().UTC()
	shipmentID, err := queryID(ctx, tx, shipmentQuery, centralHQID, regionalHQID, actorUserID, "pending", createdAt)
	if err != nil {
		return fmt.Errorf("seed pending shipment: %w", err)
	}

	for _, line := range lines {
		categoryID, ok := categoryIDs[line.categoryName]
		if !ok {
			return fmt.Errorf("seed shipment category %q not found", line.categoryName)
		}

		shipmentLineID, err := queryID(ctx, tx, shipmentLineQuery, shipmentID, categoryID, line.quantity)
		if err != nil {
			return fmt.Errorf("seed shipment line for %s: %w", line.categoryName, err)
		}
		if _, err := tx.ExecContext(ctx, movementQuery, centralHQID, categoryID, actorUserID, -line.quantity, shipmentLineID, createdAt); err != nil {
			return fmt.Errorf("seed shipment movement for %s: %w", line.categoryName, err)
		}
	}

	return nil
}

func migrationsDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "db/migrations"
	}

	return filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations")
}

func SeedContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}
