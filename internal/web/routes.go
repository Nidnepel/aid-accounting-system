package web

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	centralnav "github.com/Nidnepel/aid-accounting-system/internal/web/central"
	regionalnav "github.com/Nidnepel/aid-accounting-system/internal/web/regional"
	webassets "github.com/Nidnepel/aid-accounting-system/web"
)

type Authenticator interface {
	Authenticate(ctx context.Context, login, password string) (access.SessionUser, error)
}

// HandlerDependencies carries the injected web-layer collaborators for S0.
type HandlerDependencies struct {
	Logger          *slog.Logger
	Authenticator   Authenticator
	SessionManager  *scs.SessionManager
	CentralStock    centralnav.StockService
	IntakeService   centralnav.IntakeService
	CategoryCatalog reference.CategoryRepository
}

// NewHandler builds the application HTTP handler for S0 login and route boundaries.
func NewHandler(deps HandlerDependencies) (http.Handler, error) {
	if deps.Logger == nil {
		return nil, errors.New("logger is required")
	}
	if deps.Authenticator == nil {
		return nil, errors.New("authenticator is required")
	}
	if deps.SessionManager == nil {
		return nil, errors.New("session manager is required")
	}
	if deps.CentralStock == nil {
		return nil, errors.New("central stock service is required")
	}
	if deps.IntakeService == nil {
		return nil, errors.New("intake service is required")
	}
	if deps.CategoryCatalog == nil {
		return nil, errors.New("category catalog is required")
	}

	renderer, err := NewRenderer()
	if err != nil {
		return nil, err
	}
	staticFS, err := fs.Sub(webassets.Files, "static")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	RegisterOperationalRoutes(mux)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))
	centralHandlers, err := centralnav.NewHandlers(centralnav.Dependencies{
		Renderer:        renderer,
		SessionManager:  deps.SessionManager,
		StockService:    deps.CentralStock,
		IntakeService:   deps.IntakeService,
		CategoryCatalog: deps.CategoryCatalog,
	})
	if err != nil {
		return nil, err
	}
	centralHandlers.Register(mux, func(handler http.Handler) http.Handler {
		return protectedHandler(deps.SessionManager, handler)
	})
	mux.HandleFunc("GET /login", loginPageHandler(renderer, deps.SessionManager))
	mux.HandleFunc("POST /login", loginSubmitHandler(renderer, deps.Authenticator, deps.SessionManager))
	mux.Handle("POST /logout", protectedHandler(deps.SessionManager, logoutHandler(deps.SessionManager)))
	mux.Handle("/central/", protectedHandler(deps.SessionManager, workspaceSection(renderer, centralWorkspacePageData())))
	mux.Handle("/regional/", protectedHandler(deps.SessionManager, workspaceSection(renderer, regionalWorkspacePageData())))
	mux.Handle("/photos/", protectedHandler(deps.SessionManager, placeholderSection(renderer, "Защищенные фотографии", "Доступ к фотографиям по авторизации появится в срезе отправок.")))

	return deps.SessionManager.LoadAndSave(mux), nil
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
		Title:         heading,
		Heading:       heading,
		Message:       message,
		LogoutVisible: true,
	})
}

func workspaceSection(renderer *Renderer, data WorkspacePageData) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.Render(w, http.StatusOK, "workspace", data); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
	})
}

func loginPageHandler(renderer *Renderer, sessions *scs.SessionManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if user, ok := access.GetSessionUser(r.Context(), sessions); ok {
			http.Redirect(w, r, workspacePath(*user), http.StatusSeeOther)
			return
		}

		if err := renderer.Render(w, http.StatusOK, "login", LoginPageData{
			Title:   "Вход в систему",
			Heading: "Вход в систему",
		}); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
	}
}

func loginSubmitHandler(renderer *Renderer, authenticator Authenticator, sessions *scs.SessionManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}

		user, err := authenticator.Authenticate(r.Context(), r.FormValue("login"), r.FormValue("password"))
		if err != nil {
			if err := renderer.Render(w, http.StatusUnauthorized, "login", LoginPageData{
				Title:   "Вход в систему",
				Heading: "Вход в систему",
				Error:   "Неверный логин или пароль.",
			}); err != nil {
				http.Error(w, "template rendering failed", http.StatusInternalServerError)
			}
			return
		}

		if err := sessions.RenewToken(r.Context()); err != nil {
			http.Error(w, "failed to renew session", http.StatusInternalServerError)
			return
		}

		access.PutSessionUser(r.Context(), sessions, user)
		http.Redirect(w, r, workspacePath(user), http.StatusSeeOther)
	}
}

func logoutHandler(sessions *scs.SessionManager) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		access.ClearSessionUser(r.Context(), sessions)
		if err := sessions.Destroy(r.Context()); err != nil {
			http.Error(w, "failed to clear session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
}

func protectedHandler(sessions *scs.SessionManager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := access.GetSessionUser(r.Context(), sessions)
		decision := access.CheckRouteAccess(user, r.URL.Path, r.URL.Query())
		if decision.Allowed {
			next.ServeHTTP(w, r)
			return
		}

		if decision.RedirectTo != "" {
			http.Redirect(w, r, decision.RedirectTo, decision.StatusCode)
			return
		}

		http.Error(w, http.StatusText(decision.StatusCode), decision.StatusCode)
	})
}

func workspacePath(user access.SessionUser) string {
	if user.Role == access.RoleCentralAdmin {
		return "/central/"
	}

	return "/regional/"
}

func centralWorkspacePageData() WorkspacePageData {
	page := centralnav.LandingPageData()
	nav := make([]WorkspaceNavItem, 0, len(page.Nav))
	for _, item := range page.Nav {
		nav = append(nav, WorkspaceNavItem{Label: item.Label, Href: item.Href})
	}

	return WorkspacePageData{
		Title:                page.Title,
		Heading:              page.Heading,
		Intro:                page.Intro,
		Nav:                  nav,
		WorkspaceHomeLabel:   page.Title,
		WorkspaceHomeHref:    "/central/",
		WorkspaceHomeCurrent: true,
		LogoutVisible:        true,
	}
}

func regionalWorkspacePageData() WorkspacePageData {
	page := regionalnav.LandingPageData()
	nav := make([]WorkspaceNavItem, 0, len(page.Nav))
	for _, item := range page.Nav {
		nav = append(nav, WorkspaceNavItem{Label: item.Label, Href: item.Href})
	}

	return WorkspacePageData{
		Title:                page.Title,
		Heading:              page.Heading,
		Intro:                page.Intro,
		Nav:                  nav,
		WorkspaceHomeLabel:   page.Title,
		WorkspaceHomeHref:    "/regional/",
		WorkspaceHomeCurrent: true,
		LogoutVisible:        true,
	}
}
