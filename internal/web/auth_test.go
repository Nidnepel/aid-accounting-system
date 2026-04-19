package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type stubAuthenticator struct {
	users map[string]access.SessionUser
}

type stubCentralStockService struct{}

func (stubCentralStockService) CentralStock(_ context.Context, _ int64) ([]inventory.CentralStockRow, error) {
	return []inventory.CentralStockRow{
		{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 25},
	}, nil
}

type stubIntakeService struct{}

func (stubIntakeService) RegisterIntake(_ context.Context, _ logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error) {
	return logistics.RegisterIntakeResult{IntakeID: 101}, nil
}

type stubCategoryCatalog struct{}

func (stubCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
		{ID: 11, Name: "Water", UnitOfMeasure: "bottles"},
	}, nil
}

func (s stubAuthenticator) Authenticate(_ context.Context, login, password string) (access.SessionUser, error) {
	if password != "secret123" {
		return access.SessionUser{}, access.ErrInvalidCredentials
	}

	user, ok := s.users[login]
	if !ok {
		return access.SessionUser{}, access.ErrInvalidCredentials
	}

	return user, nil
}

func TestProtectedCentralRouteRedirectsAnonymousUserToLogin(t *testing.T) {
	handler := mustNewTestHandler(t)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/login" {
		t.Fatalf("ServeHTTP() redirect = %q, want %q", location, "/login")
	}
}

func TestCentralAdminLoginCreatesSessionAndReachesCentralWorkspace(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		body, _ := io.ReadAll(response.Result().Body)
		t.Fatalf("ServeHTTP() status = %d, want %d, body = %s", response.Code, http.StatusOK, string(body))
	}
}

func TestRegionalAdminCannotAccessCentralWorkspace(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestRegionalAdminCannotSelectAnotherHeadquartersByQuery(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/stock?headquarters_id=8", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestLogoutClearsSession(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	logoutResponse := httptest.NewRecorder()
	logoutRequest := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logoutRequest.AddCookie(sessionCookie)

	handler.ServeHTTP(logoutResponse, logoutRequest)

	if logoutResponse.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", logoutResponse.Code, http.StatusSeeOther)
	}

	postLogoutResponse := httptest.NewRecorder()
	postLogoutRequest := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	postLogoutRequest.AddCookie(sessionCookie)

	handler.ServeHTTP(postLogoutResponse, postLogoutRequest)

	if postLogoutResponse.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", postLogoutResponse.Code, http.StatusSeeOther)
	}
}

func TestLoginPageDoesNotRenderLogoutControl(t *testing.T) {
	handler := mustNewTestHandler(t)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/login", nil)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Вход в систему") {
		t.Fatalf("login page missing russian heading: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), `action="/logout"`) {
		t.Fatalf("login page unexpectedly renders logout control: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), `class="shell-link`) {
		t.Fatalf("login page unexpectedly renders authenticated shell navigation: %s", response.Body.String())
	}
}

func TestAuthenticatedPageRendersPostOnlyLogoutInSharedShell(t *testing.T) {
	handler := mustNewTestHandler(t)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, `<form class="logout-form" method="post" action="/logout">`) {
		t.Fatalf("authenticated page missing POST-only logout form in shared shell: %s", body)
	}
}

func mustNewTestHandler(t *testing.T) http.Handler {
	t.Helper()

	handler, err := NewHandler(HandlerDependencies{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Authenticator: stubAuthenticator{
			users: map[string]access.SessionUser{
				"central-admin": {
					ID:             1,
					Login:          "central-admin",
					Role:           access.RoleCentralAdmin,
					HeadquartersID: 1,
				},
				"regional-admin": {
					ID:             2,
					Login:          "regional-admin",
					Role:           access.RoleRegionalAdmin,
					HeadquartersID: 7,
				},
			},
		},
		SessionManager:  access.NewSessionManager(),
		CentralStock:    stubCentralStockService{},
		IntakeService:   stubIntakeService{},
		CategoryCatalog: stubCategoryCatalog{},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}

func loginAndReturnCookie(t *testing.T, handler http.Handler, login, password string) *http.Cookie {
	t.Helper()

	form := url.Values{
		"login":    {login},
		"password": {password},
	}

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		body, _ := io.ReadAll(response.Result().Body)
		t.Fatalf("ServeHTTP() status = %d, want %d, body = %s", response.Code, http.StatusSeeOther, string(body))
	}

	for _, cookie := range response.Result().Cookies() {
		if cookie.Name != "" && cookie.Value != "" {
			return cookie
		}
	}

	t.Fatal("ServeHTTP() did not set a session cookie")
	return nil
}
