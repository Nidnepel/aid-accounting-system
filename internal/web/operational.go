package web

import (
	"net/http"
)

// RegisterOperationalRoutes mounts non-business operational endpoints.
func RegisterOperationalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
}
