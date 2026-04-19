package smoke

import (
	"context"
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
	"github.com/Nidnepel/aid-accounting-system/internal/web"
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

func TestS0RoleRoutingSmoke(t *testing.T) {
	handler := mustNewSmokeHandler(t)

	t.Run("anonymous protected access redirects to login", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusSeeOther {
			t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
		}
		if location := response.Header().Get("Location"); location != "/login" {
			t.Fatalf("ServeHTTP() redirect = %q, want %q", location, "/login")
		}
	})

	t.Run("central admin reaches central workspace", func(t *testing.T) {
		sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
		request.AddCookie(sessionCookie)

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
		}
		body := response.Body.String()
		if !strings.Contains(body, `<form class="logout-form" method="post" action="/logout">`) {
			t.Fatalf("central stock body missing visible logout path: %s", body)
		}
	})

	t.Run("regional admin is blocked from central workspace and cross-headquarters access", func(t *testing.T) {
		sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

		centralResponse := httptest.NewRecorder()
		centralRequest := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
		centralRequest.AddCookie(sessionCookie)
		handler.ServeHTTP(centralResponse, centralRequest)
		if centralResponse.Code != http.StatusForbidden {
			t.Fatalf("central access status = %d, want %d", centralResponse.Code, http.StatusForbidden)
		}

		scopedResponse := httptest.NewRecorder()
		scopedRequest := httptest.NewRequest(http.MethodGet, "/regional/stock?headquarters_id=8", nil)
		scopedRequest.AddCookie(sessionCookie)
		handler.ServeHTTP(scopedResponse, scopedRequest)
		if scopedResponse.Code != http.StatusNotFound {
			t.Fatalf("cross-headquarters status = %d, want %d", scopedResponse.Code, http.StatusNotFound)
		}
	})
}

func mustNewSmokeHandler(t *testing.T) http.Handler {
	t.Helper()

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger: slog.New(slog.NewTextHandler(testWriter{t: t}, nil)),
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
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
	}

	for _, cookie := range response.Result().Cookies() {
		if cookie.Name != "" && cookie.Value != "" {
			return cookie
		}
	}

	t.Fatal("ServeHTTP() did not set a session cookie")
	return nil
}

type testWriter struct {
	t *testing.T
}

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimSpace(string(p)))
	return len(p), nil
}
