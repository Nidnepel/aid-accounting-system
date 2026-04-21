package web

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
)

type stubRegionalStockService struct {
	rows []inventory.RegionalStockRow
	err  error
}

func (s stubRegionalStockService) RegionalStock(_ context.Context, headquartersID int64) ([]inventory.RegionalStockRow, error) {
	if s.err != nil {
		return nil, s.err
	}

	return append([]inventory.RegionalStockRow(nil), s.rows...), nil
}

type stubRegionalDistributionService struct {
	result distribution.CreateDistributionResult
	err    error
	cmd    distribution.CreateDistributionCommand
}

func (s *stubRegionalDistributionService) CreateDistribution(_ context.Context, command distribution.CreateDistributionCommand) (distribution.CreateDistributionResult, error) {
	s.cmd = command
	if s.err != nil {
		return distribution.CreateDistributionResult{}, s.err
	}

	return s.result, nil
}

func mustNewTestHandlerWithRegionalStockDeps(
	t *testing.T,
	stockService stubRegionalStockService,
	distributionService *stubRegionalDistributionService,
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
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     stubRegionalShipmentService{},
		RegionalStock:         stockService,
		RegionalDistribution:  distributionService,
		RegionalThresholds:    &stubRegionalThresholdService{},
		RegionalReplenishment: &stubRegionalReplenishmentService{},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}

func TestRegionalStockPageShowsAssignedHeadquartersStockAndDistributionEntryPoint(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, &stubRegionalDistributionService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, ">Остатки регионального штаба<") {
		t.Fatalf("regional stock page missing heading: %s", body)
	}
	if !strings.Contains(body, ">Rice<") || !strings.Contains(body, ">10<") {
		t.Fatalf("regional stock page missing stock row: %s", body)
	}
	if !strings.Contains(body, `href="/regional/distributions/new"`) {
		t.Fatalf("regional stock page missing direct distribution path: %s", body)
	}
}

func TestRegionalStockPageShowsSuccessAfterCommittedDistribution(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 6},
		},
	}, &stubRegionalDistributionService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/stock?distributed=1", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Выдача помощи сохранена, остаток регионального штаба обновлен.") {
		t.Fatalf("regional stock page missing success banner after distribution: %s", response.Body.String())
	}
}

func TestRegionalDistributionFormShowsStockContextAndNoRecipientFields(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, &stubRegionalDistributionService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/distributions/new", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, ">Доступный остаток<") {
		t.Fatalf("regional distribution form missing stock context column: %s", body)
	}
	if !strings.Contains(body, "Перейти к подтверждению") {
		t.Fatalf("regional distribution form missing confirmation action: %s", body)
	}
	if strings.Contains(body, "Получатель") || strings.Contains(body, "recipient") {
		t.Fatalf("regional distribution form unexpectedly renders recipient identity fields: %s", body)
	}
}

func TestRegionalDistributionConfirmRequiresExplicitConfirmationStep(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, &stubRegionalDistributionService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"4"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Подтверждение выдачи помощи") {
		t.Fatalf("regional distribution confirm page missing heading: %s", body)
	}
	if !strings.Contains(body, "остаток регионального штаба уменьшится") {
		t.Fatalf("regional distribution confirm page missing stock impact explanation: %s", body)
	}
	if !strings.Contains(body, `name="confirm" value="yes"`) {
		t.Fatalf("regional distribution confirm page missing explicit confirmation marker: %s", body)
	}
}

func TestRegionalDistributionRejectsImpossibleQuantityWithRussianFeedback(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, &stubRegionalDistributionService{err: distribution.ErrInsufficientStock})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"40"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(response.Body.String(), "Запрошенное количество превышает доступный остаток.") {
		t.Fatalf("regional distribution conflict missing russian feedback: %s", response.Body.String())
	}
}

func TestRegionalDistributionSuccessRedirectsBackToStockContext(t *testing.T) {
	distributionService := &stubRegionalDistributionService{
		result: distribution.CreateDistributionResult{DistributionID: 501},
	}
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, distributionService)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"4"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/regional/stock?distributed=1" {
		t.Fatalf("ServeHTTP() redirect = %q, want %q", location, "/regional/stock?distributed=1")
	}
	if distributionService.cmd.RegionalHeadquartersID != 7 {
		t.Fatalf("CreateDistribution() headquarters = %d, want 7", distributionService.cmd.RegionalHeadquartersID)
	}
	if distributionService.cmd.ActorUserID != 2 {
		t.Fatalf("CreateDistribution() actor = %d, want 2", distributionService.cmd.ActorUserID)
	}
}

func TestRegionalDistributionFormShowsRussianValidationForEmptySelection(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalStockDeps(t, stubRegionalStockService{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
		},
	}, &stubRegionalDistributionService{err: errors.New("unexpected")})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"0"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Выберите хотя бы одну категорию и укажите положительное количество.") {
		t.Fatalf("regional distribution validation missing russian message: %s", response.Body.String())
	}
}
