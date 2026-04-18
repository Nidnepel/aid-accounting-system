package web

import (
	"log/slog"
	"net/http"
)

// RegisterShellRoutes mounts the shared HTML shell, static assets, and route families.
func RegisterShellRoutes(mux *http.ServeMux, logger *slog.Logger) error {
	renderer, err := NewRenderer()
	if err != nil {
		return err
	}

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.HandleFunc("GET /login", renderPlaceholder(renderer, PlaceholderPageData{
		Title:   "Sign In",
		Heading: "Aid Accounting System",
		Message: "Authentication flow will be attached in the access slice.",
	}))
	mux.HandleFunc("POST /login", notImplementedHandler(logger, "login submit"))
	mux.HandleFunc("POST /logout", notImplementedHandler(logger, "logout"))
	mux.Handle("/central/", placeholderSection(renderer, "Central workspace", "Central route family is mounted and ready for protected pages."))
	mux.Handle("/regional/", placeholderSection(renderer, "Regional workspace", "Regional route family is mounted and ready for protected pages."))
	mux.Handle("/photos/", placeholderSection(renderer, "Protected photos", "Authorized photo access will be attached in the shipment slice."))

	return nil
}

func renderPlaceholder(renderer *Renderer, data PlaceholderPageData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.Render(w, http.StatusOK, "placeholder", data); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
	}
}

func placeholderSection(renderer *Renderer, heading, message string) http.Handler {
	return renderPlaceholder(renderer, PlaceholderPageData{
		Title:   heading,
		Heading: heading,
		Message: message,
	})
}

func notImplementedHandler(logger *slog.Logger, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("route skeleton invoked", "action", action, "path", r.URL.Path)
		http.Error(w, "route skeleton only", http.StatusNotImplemented)
	}
}
