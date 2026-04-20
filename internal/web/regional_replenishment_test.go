package web

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type stubRegionalReplenishmentService struct {
	result  messaging.SendReplenishmentResult
	err     error
	command messaging.SendReplenishmentCommand
}

func (s *stubRegionalReplenishmentService) SendReplenishment(_ context.Context, command messaging.SendReplenishmentCommand) (messaging.SendReplenishmentResult, error) {
	s.command = command
	if s.err != nil {
		return s.result, s.err
	}

	return s.result, nil
}

type emptyCategoryCatalog struct{}

func (emptyCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return nil, nil
}

func mustNewTestHandlerWithReplenishmentDeps(
	t *testing.T,
	categoryCatalog reference.CategoryRepository,
	replenishmentService *stubRegionalReplenishmentService,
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
		CategoryCatalog:       categoryCatalog,
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     stubRegionalShipmentService{},
		RegionalStock:         stubRegionalStockService{},
		RegionalDistribution:  &stubRegionalDistributionService{},
		RegionalThresholds:    &stubRegionalThresholdService{},
		RegionalReplenishment: replenishmentService,
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}

func TestRegionalReplenishmentPageExplainsTransientVKOnlyFlow(t *testing.T) {
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, &stubRegionalReplenishmentService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/replenishment", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, ">Запрос пополнения<") {
		t.Fatalf("replenishment page missing heading: %s", body)
	}
	if !strings.Contains(body, "Будет отправлено VK-сообщение") {
		t.Fatalf("replenishment page missing VK-only explanation: %s", body)
	}
	if !strings.Contains(body, "Остаток вашего штаба не изменится") {
		t.Fatalf("replenishment page missing no-stock-change explanation: %s", body)
	}
	if !strings.Contains(body, "Документ в системе не будет сохранен") {
		t.Fatalf("replenishment page missing no-persistence explanation: %s", body)
	}
}

func TestRegionalReplenishmentPageShowsEmptyStateWhenCategoryCatalogIsEmpty(t *testing.T) {
	handler := mustNewTestHandlerWithReplenishmentDeps(t, emptyCategoryCatalog{}, &stubRegionalReplenishmentService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/replenishment", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Сейчас нет категорий для запроса пополнения.") {
		t.Fatalf("replenishment page missing empty state: %s", response.Body.String())
	}
}

func TestRegionalReplenishmentPageShowsSuccessAfterRedirect(t *testing.T) {
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, &stubRegionalReplenishmentService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/replenishment?sent=1", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "VK-сообщение с запросом пополнения отправлено.") {
		t.Fatalf("replenishment page missing success banner: %s", response.Body.String())
	}
}

func TestRegionalReplenishmentSubmitRedirectsOnSuccess(t *testing.T) {
	replenishmentService := &stubRegionalReplenishmentService{
		result: messaging.SendReplenishmentResult{
			TotalRecipients:     1,
			DeliveredRecipients: 1,
		},
	}
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, replenishmentService)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"3", "1"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/regional/replenishment?sent=1" {
		t.Fatalf("ServeHTTP() redirect = %q, want %q", location, "/regional/replenishment?sent=1")
	}
	if replenishmentService.command.RegionalHeadquartersID != 7 {
		t.Fatalf("SendReplenishment() headquarters id = %d, want 7", replenishmentService.command.RegionalHeadquartersID)
	}
	if len(replenishmentService.command.Lines) != 2 {
		t.Fatalf("SendReplenishment() lines = %d, want 2", len(replenishmentService.command.Lines))
	}
}

func TestRegionalReplenishmentSubmitRejectsEmptySelectionWithRussianValidation(t *testing.T) {
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, &stubRegionalReplenishmentService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"0", ""},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Выберите хотя бы одну категорию и укажите положительное количество.") {
		t.Fatalf("replenishment form missing russian validation: %s", response.Body.String())
	}
}

func TestRegionalReplenishmentSubmitShowsMissingBindingFailureWithRetry(t *testing.T) {
	replenishmentService := &stubRegionalReplenishmentService{
		result: messaging.SendReplenishmentResult{
			TotalRecipients:       2,
			SkippedMissingBinding: 2,
		},
		err: messaging.ErrNoReachableReplenishmentRecipients,
	}
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, replenishmentService)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"5", "0"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusConflict {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(body, "Не найден ни один настроенный VK-получатель центрального штаба.") {
		t.Fatalf("replenishment page missing missing-binding error: %s", body)
	}
	if !strings.Contains(body, "Повторите попытку") {
		t.Fatalf("replenishment page missing retry guidance: %s", body)
	}
}

func TestRegionalReplenishmentSubmitShowsVKFailureWithoutPretendingSuccess(t *testing.T) {
	replenishmentService := &stubRegionalReplenishmentService{
		result: messaging.SendReplenishmentResult{
			TotalRecipients:     2,
			DeliveredRecipients: 1,
			FailedRecipients:    1,
		},
		err: fmt.Errorf("%w: vk down", messaging.ErrReplenishmentDeliveryFailed),
	}
	handler := mustNewTestHandlerWithReplenishmentDeps(t, stubCategoryCatalog{}, replenishmentService)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/replenishment",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"4", "1"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusBadGateway {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	if !strings.Contains(body, "Не удалось доставить VK-сообщение всем получателям центрального штаба.") {
		t.Fatalf("replenishment page missing VK failure message: %s", body)
	}
	if strings.Contains(body, "VK-сообщение с запросом пополнения отправлено.") {
		t.Fatalf("replenishment page incorrectly shows success on VK failure: %s", body)
	}
}
