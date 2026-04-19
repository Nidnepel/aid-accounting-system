package platform

import (
	"context"
	"database/sql"
	"errors"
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
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

// Application is the single approved startup path for the MVP server.
type Application struct {
	config     Config
	logger     *slog.Logger
	timezone   *time.Location
	storageDir string
	db         *sql.DB
	server     *http.Server
}

// NewApplication wires config, logging, storage, and the root HTTP shell.
func NewApplication(cfg Config) (*Application, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	timezone, err := time.LoadLocation(cfg.AppTimezone)
	if err != nil {
		return nil, fmt.Errorf("load app timezone: %w", err)
	}

	if err := os.MkdirAll(cfg.StorageRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create storage root: %w", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := openDatabase(startupCtx, cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}

	if err := runMigrations(startupCtx, db); err != nil {
		_ = db.Close()
		return nil, err
	}

	shipmentPhotoService := media.NewService(
		media.NewSQLRepository(db),
		filepath.Join(cfg.StorageRoot, "shipments"),
		time.Now,
	)
	accessRepo := access.NewRepository(db)
	var vkTransport messaging.VKTransport
	if cfg.VKEnabled {
		vkTransport = NewVKTransport(cfg.VKAPIToken)
	}
	discrepancyNotifier := messaging.NewDiscrepancyNotifier(
		accessRepo,
		vkTransport,
		logger,
	)

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger:         logger,
		Authenticator:  access.NewService(accessRepo),
		SessionManager: access.NewSessionManager(),
		CentralStock:   inventory.NewService(inventory.NewSQLLedgerRepository(db)),
		IntakeService: logistics.NewServiceWithTransactor(
			logistics.NewSQLIntakeRepository(db),
			logistics.NewSQLCategoryRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			logistics.NewSQLTransactor(db),
		),
		CategoryCatalog: reference.NewSQLCategoryRepository(db),
		RegionalHQs:     reference.NewSQLHeadquartersRepository(db),
		ShipmentService: logistics.NewShipmentServiceWithTransactor(
			logistics.NewSQLShipmentRepository(db),
			logistics.NewSQLShipmentStockRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			logistics.NewSQLTransactor(db),
		),
		ShipmentPhotos: shipmentPhotoService,
		RegionalShipments: logistics.NewShipmentReceptionServiceWithDependencies(
			logistics.NewSQLShipmentRepository(db),
			logistics.NewSQLMovementRepository(db),
			time.Now,
			logistics.NewSQLTransactor(db),
			discrepancyNotifier,
		),
	})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("build web handler: %w", err)
	}

	app := &Application{
		config:     cfg,
		logger:     logger,
		timezone:   timezone,
		storageDir: cfg.StorageRoot,
		db:         db,
	}

	app.server = &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           withRequestLogging(logger, withRequestID(handler)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return app, nil
}

// Run starts the HTTP server and shuts it down gracefully when the context ends.
func (a *Application) Run(ctx context.Context) error {
	defer func() {
		if a.db != nil {
			_ = a.db.Close()
		}
	}()

	serverErrors := make(chan error, 1)

	go func() {
		a.logger.Info("starting server", "addr", a.server.Addr, "timezone", a.timezone.String())
		err := a.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return
		}
		serverErrors <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		a.logger.Info("shutting down server")
		return a.server.Shutdown(shutdownCtx)
	case err := <-serverErrors:
		return err
	}
}
