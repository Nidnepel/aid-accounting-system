package platform

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"
)

type container struct {
	logger   *slog.Logger
	timezone *time.Location
	db       *sql.DB
	server   *http.Server
}
