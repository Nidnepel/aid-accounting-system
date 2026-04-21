package smoke

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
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

type stubRegionalHeadquartersCatalog struct{}

type stubShipmentService struct{}

type stubShipmentPhotoService struct{}

func (stubCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
	}, nil
}

func (stubRegionalHeadquartersCatalog) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	return []reference.Headquarters{
		{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
	}, nil
}

func (stubShipmentService) CreateShipment(_ context.Context, _ logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error) {
	return logistics.CreateShipmentResult{ShipmentID: 501}, nil
}

func (stubShipmentService) PendingShipments(_ context.Context, originHeadquartersID int64) ([]logistics.PendingShipment, error) {
	return nil, nil
}

func (stubShipmentService) ShipmentDetail(_ context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error) {
	return logistics.ShipmentDetail{
		ID:                          shipmentID,
		OriginHeadquartersID:        originHeadquartersID,
		DestinationHeadquartersID:   7,
		DestinationHeadquartersName: "Региональный штаб 1",
		Status:                      logistics.ShipmentStatusPending,
		CreatedAt:                   time.Now(),
		Lines: []logistics.ShipmentDetailLine{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, nil
}

func (stubShipmentPhotoService) SaveShipmentPhoto(_ context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (media.ShipmentPhoto, error) {
	return media.ShipmentPhoto{ID: 901, ShipmentID: shipmentID, OriginalFilename: originalFilename, ContentType: contentType, CreatedAt: time.Now()}, nil
}

func (stubShipmentPhotoService) ListShipmentPhotos(_ context.Context, shipmentID int64) ([]media.ShipmentPhoto, error) {
	return nil, nil
}

func (stubShipmentPhotoService) OpenShipmentPhoto(_ context.Context, photoID int64) (media.ShipmentPhoto, io.ReadCloser, error) {
	return media.ShipmentPhoto{ID: photoID, ShipmentID: 501, OriginalFilename: "shipment.jpg", ContentType: "image/jpeg"}, io.NopCloser(strings.NewReader("photo")), nil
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
		SessionManager:        access.NewSessionManager(),
		CentralStock:          stubCentralStockService{},
		IntakeService:         stubIntakeService{},
		CategoryCatalog:       stubCategoryCatalog{},
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     noopRegionalShipmentService{},
		RegionalStock:         noopRegionalStockService{},
		RegionalDistribution:  noopRegionalDistributionService{},
		RegionalThresholds:    noopRegionalThresholdService{},
		RegionalReplenishment: noopRegionalReplenishmentService{},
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
