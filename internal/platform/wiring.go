package platform

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
	platformsqltx "github.com/Nidnepel/aid-accounting-system/internal/platform/sqltx"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

func buildContainer(cfg Config) (container, error) {
	if err := cfg.Validate(); err != nil {
		return container{}, err
	}

	timezone, err := time.LoadLocation(cfg.AppTimezone)
	if err != nil {
		return container{}, fmt.Errorf("load app timezone: %w", err)
	}

	if err := os.MkdirAll(cfg.StorageRoot, 0o755); err != nil {
		return container{}, fmt.Errorf("create storage root: %w", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := openDatabase(startupCtx, cfg.DatabaseDSN)
	if err != nil {
		return container{}, err
	}

	if err := runMigrations(startupCtx, db); err != nil {
		_ = db.Close()
		return container{}, err
	}

	handler, err := buildHTTPHandler(cfg, logger, db)
	if err != nil {
		_ = db.Close()
		return container{}, err
	}

	return container{
		logger:   logger,
		timezone: timezone,
		db:       db,
		server: &http.Server{
			Addr:              ":" + cfg.AppPort,
			Handler:           withRequestLogging(logger, withRequestID(handler)),
			ReadHeaderTimeout: 5 * time.Second,
		},
	}, nil
}

func buildHTTPHandler(cfg Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	sessionManager := access.NewSessionManager()
	accessRepo := access.NewRepository(db)
	sqlTransactor := platformsqltx.NewSQLTransactor(db)

	shipmentPhotoService := media.NewService(
		media.NewSQLRepository(db),
		filepath.Join(cfg.StorageRoot, "shipments"),
		time.Now,
	)

	var vkTransport messaging.VKTransport
	if cfg.VKEnabled {
		vkTransport = NewVKTransport(cfg.VKAPIToken)
	}

	discrepancyNotifier := messaging.NewDiscrepancyNotifier(accessRepo, vkTransport, logger)

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger:         logger,
		Authenticator:  access.NewService(accessRepo),
		SessionManager: sessionManager,
		CentralStock:   inventory.NewService(inventory.NewSQLLedgerRepository(db)),
		IntakeService: logistics.NewServiceWithTransactor(
			logistics.NewSQLIntakeRepository(db),
			logistics.NewSQLCategoryRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			sqlTransactor,
		),
		CategoryCatalog: reference.NewSQLCategoryRepository(db),
		RegionalHQs:     reference.NewSQLHeadquartersRepository(db),
		ShipmentService: logistics.NewShipmentServiceWithTransactor(
			logistics.NewSQLShipmentRepository(db),
			logistics.NewSQLShipmentStockRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			sqlTransactor,
		),
		ShipmentPhotos: shipmentPhotoService,
		RegionalShipments: logistics.NewShipmentReceptionServiceWithDependencies(
			logistics.NewSQLShipmentRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			sqlTransactor,
			discrepancyNotifier,
		),
	})
	if err != nil {
		return nil, fmt.Errorf("build web handler: %w", err)
	}

	return handler, nil
}
