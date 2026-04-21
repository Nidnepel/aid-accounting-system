package web

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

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
	Logger                *slog.Logger
	Authenticator         Authenticator
	SessionManager        *scs.SessionManager
	CentralStock          centralnav.StockService
	IntakeService         centralnav.IntakeService
	CategoryCatalog       reference.CategoryRepository
	CategoryManager       centralnav.CategoryManager
	RegionalHQs           reference.HeadquartersRepository
	HeadquartersManager   centralnav.HeadquartersManager
	AccountManager        centralnav.AccountManager
	ShipmentService       centralnav.ShipmentService
	ShipmentPhotos        centralnav.ShipmentPhotoService
	RegionalShipments     regionalnav.ShipmentService
	RegionalStock         regionalnav.StockService
	RegionalDistribution  regionalnav.DistributionService
	RegionalThresholds    regionalnav.ThresholdService
	RegionalReplenishment regionalnav.ReplenishmentService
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
	if deps.RegionalHQs == nil {
		return nil, errors.New("regional headquarters catalog is required")
	}
	if deps.ShipmentService == nil {
		return nil, errors.New("shipment service is required")
	}
	if deps.ShipmentPhotos == nil {
		return nil, errors.New("shipment photo service is required")
	}
	if deps.RegionalShipments == nil {
		return nil, errors.New("regional shipment service is required")
	}
	if deps.RegionalStock == nil {
		return nil, errors.New("regional stock service is required")
	}
	if deps.RegionalDistribution == nil {
		return nil, errors.New("regional distribution service is required")
	}
	if deps.RegionalThresholds == nil {
		return nil, errors.New("regional threshold service is required")
	}
	if deps.RegionalReplenishment == nil {
		return nil, errors.New("regional replenishment service is required")
	}
	if deps.CategoryManager == nil {
		deps.CategoryManager = categoryManagerFallback{catalog: deps.CategoryCatalog}
	}
	if deps.HeadquartersManager == nil {
		deps.HeadquartersManager = headquartersManagerFallback{catalog: deps.RegionalHQs}
	}
	if deps.AccountManager == nil {
		deps.AccountManager = accountManagerFallback{}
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
		Renderer:            renderer,
		SessionManager:      deps.SessionManager,
		StockService:        deps.CentralStock,
		IntakeService:       deps.IntakeService,
		CategoryCatalog:     deps.CategoryCatalog,
		CategoryManager:     deps.CategoryManager,
		RegionalHQs:         deps.RegionalHQs,
		HeadquartersManager: deps.HeadquartersManager,
		AccountManager:      deps.AccountManager,
		ShipmentService:     deps.ShipmentService,
		ShipmentPhotos:      deps.ShipmentPhotos,
	})
	if err != nil {
		return nil, err
	}
	regionalHandlers, err := regionalnav.NewHandlers(regionalnav.Dependencies{
		Renderer:             renderer,
		SessionManager:       deps.SessionManager,
		ShipmentService:      deps.RegionalShipments,
		StockService:         deps.RegionalStock,
		DistributionService:  deps.RegionalDistribution,
		ThresholdService:     deps.RegionalThresholds,
		CategoryCatalog:      deps.CategoryCatalog,
		ReplenishmentService: deps.RegionalReplenishment,
	})
	if err != nil {
		return nil, err
	}
	centralHandlers.Register(mux, func(handler http.Handler) http.Handler {
		return protectedHandler(deps.SessionManager, handler)
	})
	regionalHandlers.Register(mux, func(handler http.Handler) http.Handler {
		return protectedHandler(deps.SessionManager, handler)
	})
	mux.HandleFunc("GET /login", loginPageHandler(renderer, deps.SessionManager))
	mux.HandleFunc("POST /login", loginSubmitHandler(renderer, deps.Authenticator, deps.SessionManager))
	mux.Handle("POST /logout", protectedHandler(deps.SessionManager, logoutHandler(deps.SessionManager)))
	mux.Handle("/central/", protectedHandler(deps.SessionManager, workspaceSection(renderer, centralWorkspacePageData())))
	mux.Handle("/regional/", protectedHandler(deps.SessionManager, workspaceSection(renderer, regionalWorkspacePageData())))
	mux.Handle("GET /photos/{photoID}", protectedHandler(deps.SessionManager, photoHandler(deps.SessionManager, deps.ShipmentService, deps.ShipmentPhotos)))

	return deps.SessionManager.LoadAndSave(mux), nil
}

type categoryManagerFallback struct {
	catalog reference.CategoryRepository
}

func (f categoryManagerFallback) ListCategories(ctx context.Context) ([]reference.Category, error) {
	return f.catalog.ListCategories(ctx)
}

func (categoryManagerFallback) GetCategory(_ context.Context, _ int64) (reference.Category, error) {
	return reference.Category{}, reference.ErrCategoryNotFound
}

func (categoryManagerFallback) CreateCategory(_ context.Context, _ reference.CreateCategoryInput) (reference.Category, error) {
	return reference.Category{}, reference.ErrInvalidCategory
}

func (categoryManagerFallback) UpdateCategory(_ context.Context, _ reference.UpdateCategoryInput) (reference.Category, error) {
	return reference.Category{}, reference.ErrInvalidCategory
}

type headquartersManagerFallback struct {
	catalog reference.HeadquartersRepository
}

func (f headquartersManagerFallback) ListHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	return nil, nil
}

func (f headquartersManagerFallback) ListRegionalHeadquarters(ctx context.Context) ([]reference.Headquarters, error) {
	return f.catalog.ListRegionalHeadquarters(ctx)
}

func (headquartersManagerFallback) GetHeadquarters(_ context.Context, _ int64) (reference.Headquarters, error) {
	return reference.Headquarters{}, reference.ErrHeadquartersNotFound
}

func (headquartersManagerFallback) CreateHeadquarters(_ context.Context, _ reference.CreateHeadquartersInput) (reference.Headquarters, error) {
	return reference.Headquarters{}, reference.ErrInvalidHeadquarters
}

func (headquartersManagerFallback) UpdateHeadquarters(_ context.Context, _ reference.UpdateHeadquartersInput) (reference.Headquarters, error) {
	return reference.Headquarters{}, reference.ErrInvalidHeadquarters
}

type accountManagerFallback struct{}

func (accountManagerFallback) ListAccounts(_ context.Context) ([]access.ManagedAccount, error) {
	return nil, access.ErrInvalidAccount
}

func (accountManagerFallback) GetAccount(_ context.Context, _ int64) (access.ManagedAccount, error) {
	return access.ManagedAccount{}, access.ErrAccountNotFound
}

func (accountManagerFallback) CreateAccount(_ context.Context, _ access.CreateAccountInput) (access.ManagedAccount, error) {
	return access.ManagedAccount{}, access.ErrInvalidAccount
}

func (accountManagerFallback) UpdateAccount(_ context.Context, _ access.UpdateAccountInput) (access.ManagedAccount, error) {
	return access.ManagedAccount{}, access.ErrInvalidAccount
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
		WorkspaceHomeLabel:   "",
		WorkspaceHomeHref:    "/central/",
		WorkspaceHomeCurrent: false,
		LogoutVisible:        true,
	}
}

func photoHandler(
	sessions *scs.SessionManager,
	shipments centralnav.ShipmentService,
	photos centralnav.ShipmentPhotoService,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := access.GetSessionUser(r.Context(), sessions)
		if !ok {
			http.Error(w, "missing session user", http.StatusUnauthorized)
			return
		}
		if user.Role != access.RoleCentralAdmin {
			http.NotFound(w, r)
			return
		}

		photoID, err := parsePositiveInt64(r.PathValue("photoID"))
		if err != nil {
			http.NotFound(w, r)
			return
		}

		photo, file, err := photos.OpenShipmentPhoto(r.Context(), photoID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to open shipment photo", http.StatusInternalServerError)
			return
		}
		defer func() {
			_ = file.Close()
		}()

		if _, err := shipments.ShipmentDetail(r.Context(), photo.ShipmentID, user.HeadquartersID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to authorize shipment photo", http.StatusInternalServerError)
			return
		}

		contentType := photo.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", `inline; filename="`+photo.OriginalFilename+`"`)
		if _, err := io.Copy(w, file); err != nil {
			http.Error(w, "failed to stream shipment photo", http.StatusInternalServerError)
		}
	})
}

func parsePositiveInt64(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, errors.New("invalid id")
	}

	return parsed, nil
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
		WorkspaceHomeLabel:   "",
		WorkspaceHomeHref:    "/regional/",
		WorkspaceHomeCurrent: false,
		LogoutVisible:        true,
	}
}
