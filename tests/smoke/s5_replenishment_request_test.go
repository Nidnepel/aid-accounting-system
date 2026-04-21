package smoke

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type s5SmokeState struct {
	rows    []inventory.RegionalStockRow
	result  messaging.SendReplenishmentResult
	err     error
	command messaging.SendReplenishmentCommand
}

func newS5SmokeState() *s5SmokeState {
	return &s5SmokeState{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 9},
			{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottle", Quantity: 5},
		},
	}
}

func (s *s5SmokeState) RegionalStock(_ context.Context, headquartersID int64) ([]inventory.RegionalStockRow, error) {
	rows := make([]inventory.RegionalStockRow, 0, len(s.rows))
	for _, row := range s.rows {
		rows = append(rows, row)
	}

	return rows, nil
}

func (s *s5SmokeState) SendReplenishment(_ context.Context, command messaging.SendReplenishmentCommand) (messaging.SendReplenishmentResult, error) {
	s.command = command
	return s.result, s.err
}

type s5SmokeCategoryCatalog struct{}

func (s5SmokeCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
		{ID: 11, Name: "Water", UnitOfMeasure: "bottle"},
	}, nil
}

func TestS5ReplenishmentRequestSmoke(t *testing.T) {
	state := newS5SmokeState()
	handler := mustNewS5SmokeHandler(t, state)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	pageResponse := httptest.NewRecorder()
	pageRequest := httptest.NewRequest(http.MethodGet, "/regional/replenishment", nil)
	pageRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(pageResponse, pageRequest)

	if pageResponse.Code != http.StatusOK {
		t.Fatalf("replenishment page status = %d, want %d", pageResponse.Code, http.StatusOK)
	}
	if !strings.Contains(pageResponse.Body.String(), "Будет отправлено VK-сообщение") {
		t.Fatalf("replenishment page missing transient explanation: %s", pageResponse.Body.String())
	}

	beforeStockResponse := httptest.NewRecorder()
	beforeStockRequest := httptest.NewRequest(http.MethodGet, "/regional/stock", nil)
	beforeStockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(beforeStockResponse, beforeStockRequest)

	if beforeStockResponse.Code != http.StatusOK {
		t.Fatalf("stock before replenishment status = %d, want %d", beforeStockResponse.Code, http.StatusOK)
	}
	if !strings.Contains(beforeStockResponse.Body.String(), ">9<") || !strings.Contains(beforeStockResponse.Body.String(), ">5<") {
		t.Fatalf("stock before replenishment missing seeded quantities: %s", beforeStockResponse.Body.String())
	}

	state.result = messaging.SendReplenishmentResult{
		TotalRecipients:     1,
		DeliveredRecipients: 1,
	}
	state.err = nil

	successResponse := httptest.NewRecorder()
	successRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"3", "1"},
		}.Encode()),
	)
	successRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	successRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(successResponse, successRequest)

	if successResponse.Code != http.StatusSeeOther {
		t.Fatalf("replenishment success status = %d, want %d", successResponse.Code, http.StatusSeeOther)
	}
	if location := successResponse.Header().Get("Location"); location != "/regional/replenishment?sent=1" {
		t.Fatalf("replenishment success redirect = %q, want %q", location, "/regional/replenishment?sent=1")
	}
	if len(state.command.Lines) != 2 {
		t.Fatalf("replenishment command lines = %d, want 2", len(state.command.Lines))
	}

	successPageResponse := httptest.NewRecorder()
	successPageRequest := httptest.NewRequest(http.MethodGet, successResponse.Header().Get("Location"), nil)
	successPageRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(successPageResponse, successPageRequest)

	if successPageResponse.Code != http.StatusOK {
		t.Fatalf("replenishment success page status = %d, want %d", successPageResponse.Code, http.StatusOK)
	}
	if !strings.Contains(successPageResponse.Body.String(), "VK-сообщение с запросом пополнения отправлено.") {
		t.Fatalf("replenishment success page missing success banner: %s", successPageResponse.Body.String())
	}

	afterStockResponse := httptest.NewRecorder()
	afterStockRequest := httptest.NewRequest(http.MethodGet, "/regional/stock", nil)
	afterStockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(afterStockResponse, afterStockRequest)

	if afterStockResponse.Code != http.StatusOK {
		t.Fatalf("stock after replenishment status = %d, want %d", afterStockResponse.Code, http.StatusOK)
	}
	if !strings.Contains(afterStockResponse.Body.String(), ">9<") || !strings.Contains(afterStockResponse.Body.String(), ">5<") {
		t.Fatalf("replenishment changed stock unexpectedly: %s", afterStockResponse.Body.String())
	}

	state.result = messaging.SendReplenishmentResult{
		TotalRecipients:       2,
		SkippedMissingBinding: 2,
	}
	state.err = messaging.ErrNoReachableReplenishmentRecipients

	missingBindingResponse := httptest.NewRecorder()
	missingBindingRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"2", "0"},
		}.Encode()),
	)
	missingBindingRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	missingBindingRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(missingBindingResponse, missingBindingRequest)

	if missingBindingResponse.Code != http.StatusConflict {
		t.Fatalf("missing binding status = %d, want %d", missingBindingResponse.Code, http.StatusConflict)
	}
	if !strings.Contains(missingBindingResponse.Body.String(), "Не найден ни один настроенный VK-получатель центрального штаба.") {
		t.Fatalf("missing binding page missing error: %s", missingBindingResponse.Body.String())
	}

	state.result = messaging.SendReplenishmentResult{
		TotalRecipients:     2,
		DeliveredRecipients: 1,
		FailedRecipients:    1,
	}
	state.err = fmt.Errorf("%w: vk down", messaging.ErrReplenishmentDeliveryFailed)

	vkFailureResponse := httptest.NewRecorder()
	vkFailureRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"4", "0"},
		}.Encode()),
	)
	vkFailureRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	vkFailureRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(vkFailureResponse, vkFailureRequest)

	if vkFailureResponse.Code != http.StatusBadGateway {
		t.Fatalf("vk failure status = %d, want %d", vkFailureResponse.Code, http.StatusBadGateway)
	}
	if !strings.Contains(vkFailureResponse.Body.String(), "Не удалось доставить VK-сообщение всем получателям центрального штаба.") {
		t.Fatalf("vk failure page missing delivery error: %s", vkFailureResponse.Body.String())
	}

	state.result = messaging.SendReplenishmentResult{
		TotalRecipients:     1,
		DeliveredRecipients: 1,
	}
	state.err = nil

	retryResponse := httptest.NewRecorder()
	retryRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"4", "0"},
		}.Encode()),
	)
	retryRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	retryRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(retryResponse, retryRequest)

	if retryResponse.Code != http.StatusSeeOther {
		t.Fatalf("retry status = %d, want %d", retryResponse.Code, http.StatusSeeOther)
	}
}

func mustNewS5SmokeHandler(t *testing.T, state *s5SmokeState) http.Handler {
	t.Helper()

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger: slog.New(slog.NewTextHandler(testWriter{t: t}, nil)),
		Authenticator: stubAuthenticator{
			users: map[string]access.SessionUser{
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
		CategoryCatalog:       s5SmokeCategoryCatalog{},
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     noopRegionalShipmentService{},
		RegionalStock:         state,
		RegionalDistribution:  noopRegionalDistributionService{},
		RegionalThresholds:    noopRegionalThresholdService{},
		RegionalReplenishment: state,
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}
