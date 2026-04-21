package platform

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Application is the single approved startup path for the MVP server.
type Application struct {
	logger   *slog.Logger
	timezone *time.Location
	db       *sql.DB
	server   *http.Server
}

// NewApplication builds the runtime container and returns the lifecycle host.
func NewApplication(cfg Config) (*Application, error) {
	container, err := buildContainer(cfg)
	if err != nil {
		return nil, err
	}

	return newApplication(container), nil
}

func newApplication(container container) *Application {
	return &Application{
		logger:   container.logger,
		timezone: container.timezone,
		db:       container.db,
		server:   container.server,
	}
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
