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
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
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

type stubRegionalHeadquartersCatalog struct{}

type stubShipmentService struct {
	pending    []logistics.PendingShipment
	detail     logistics.ShipmentDetail
	createErr  error
	createFunc func(command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error)
}

type stubShipmentPhotoService struct {
	photos    []media.ShipmentPhoto
	openPhoto media.ShipmentPhoto
	openBody  string
	openErr   error
}

func (stubCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
		{ID: 11, Name: "Water", UnitOfMeasure: "bottles"},
	}, nil
}

func (stubRegionalHeadquartersCatalog) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	return []reference.Headquarters{
		{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
	}, nil
}

func (s stubShipmentService) CreateShipment(_ context.Context, command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error) {
	if s.createFunc != nil {
		return s.createFunc(command)
	}
	if s.createErr != nil {
		return logistics.CreateShipmentResult{}, s.createErr
	}

	return logistics.CreateShipmentResult{ShipmentID: 501}, nil
}

func (s stubShipmentService) PendingShipments(_ context.Context, originHeadquartersID int64) ([]logistics.PendingShipment, error) {
	return append([]logistics.PendingShipment(nil), s.pending...), nil
}

func (s stubShipmentService) ShipmentDetail(_ context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error) {
	if s.detail.ID == 0 {
		return logistics.ShipmentDetail{
			ID:                          shipmentID,
			OriginHeadquartersID:        originHeadquartersID,
			DestinationHeadquartersID:   7,
			DestinationHeadquartersName: "Региональный штаб 1",
			Status:                      logistics.ShipmentStatusPending,
			CreatedAt:                   time.Now(),
			Lines: []logistics.ShipmentDetailLine{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 25},
			},
		}, nil
	}

	return s.detail, nil
}

func (s stubShipmentPhotoService) SaveShipmentPhoto(_ context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (media.ShipmentPhoto, error) {
	return media.ShipmentPhoto{
		ID:               900 + shipmentID,
		ShipmentID:       shipmentID,
		StoragePath:      "7/test.jpg",
		OriginalFilename: originalFilename,
		ContentType:      contentType,
		CreatedAt:        time.Now(),
	}, nil
}

func (s stubShipmentPhotoService) ListShipmentPhotos(_ context.Context, shipmentID int64) ([]media.ShipmentPhoto, error) {
	if len(s.photos) == 0 {
		return nil, nil
	}

	return append([]media.ShipmentPhoto(nil), s.photos...), nil
}

func (s stubShipmentPhotoService) OpenShipmentPhoto(_ context.Context, photoID int64) (media.ShipmentPhoto, io.ReadCloser, error) {
	if s.openErr != nil {
		return media.ShipmentPhoto{}, nil, s.openErr
	}

	photo := s.openPhoto
	if photo.ID == 0 {
		photo = media.ShipmentPhoto{
			ID:               photoID,
			ShipmentID:       501,
			OriginalFilename: "shipment.jpg",
			ContentType:      "image/jpeg",
		}
	}

	body := s.openBody
	if body == "" {
		body = "fake image bytes"
	}

	return photo, io.NopCloser(strings.NewReader(body)), nil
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

	return mustNewTestHandlerWithRegionalDeps(t, stubRegionalShipmentService{})
}

func mustNewTestHandlerWithDeps(t *testing.T, shipmentService stubShipmentService, shipmentPhotos stubShipmentPhotoService) http.Handler {
	t.Helper()

	return mustNewTestHandlerWithAllDeps(t, shipmentService, shipmentPhotos, stubRegionalShipmentService{})
}

func mustNewTestHandlerWithRegionalDeps(t *testing.T, regionalShipmentService stubRegionalShipmentService) http.Handler {
	t.Helper()

	return mustNewTestHandlerWithAllDeps(t, stubShipmentService{}, stubShipmentPhotoService{}, regionalShipmentService)
}

func mustNewTestHandlerWithAllDeps(
	t *testing.T,
	shipmentService stubShipmentService,
	shipmentPhotos stubShipmentPhotoService,
	regionalShipmentService stubRegionalShipmentService,
) http.Handler {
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
		SessionManager:        access.NewSessionManager(),
		CentralStock:          stubCentralStockService{},
		IntakeService:         stubIntakeService{},
		CategoryCatalog:       stubCategoryCatalog{},
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       shipmentService,
		ShipmentPhotos:        shipmentPhotos,
		RegionalShipments:     regionalShipmentService,
		RegionalStock:         stubRegionalStockService{},
		RegionalDistribution:  &stubRegionalDistributionService{},
		RegionalThresholds:    &stubRegionalThresholdService{},
		RegionalReplenishment: &stubRegionalReplenishmentService{},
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
