package platform

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// Application is the single approved startup path for the MVP server.
type Application struct {
	config     Config
	logger     *slog.Logger
	mux        *http.ServeMux
	timezone   *time.Location
	storageDir string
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
	mux := newServeMux()

	app := &Application{
		config:     cfg,
		logger:     logger,
		mux:        mux,
		timezone:   timezone,
		storageDir: cfg.StorageRoot,
	}

	app.server = &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return app, nil
}

// Run starts the HTTP server and shuts it down gracefully when the context ends.
func (a *Application) Run(ctx context.Context) error {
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
