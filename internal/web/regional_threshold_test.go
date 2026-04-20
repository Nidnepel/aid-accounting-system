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
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type stubRegionalThresholdService struct {
	settings     []reference.ThresholdSetting
	err          error
	replaceErr   error
	replacedHQID int64
	replacedRows []reference.SaveThresholdInput
}

func (s *stubRegionalThresholdService) ThresholdSettings(_ context.Context, headquartersID int64) ([]reference.ThresholdSetting, error) {
	if s.err != nil {
		return nil, s.err
	}

	return append([]reference.ThresholdSetting(nil), s.settings...), nil
}

func (s *stubRegionalThresholdService) ReplaceThresholds(_ context.Context, headquartersID int64, rows []reference.SaveThresholdInput) error {
	s.replacedHQID = headquartersID
	s.replacedRows = append([]reference.SaveThresholdInput(nil), rows...)
	return s.replaceErr
}

func mustNewTestHandlerWithRegionalThresholdDeps(
	t *testing.T,
	stockService stubRegionalStockService,
	distributionService *stubRegionalDistributionService,
	thresholdService *stubRegionalThresholdService,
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
		RegionalThresholds:    thresholdService,
		RegionalReplenishment: &stubRegionalReplenishmentService{},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}

func TestRegionalThresholdsPageShowsCurrentValuesForAssignedHeadquarters(t *testing.T) {
	quantity := int64(6)
	handler := mustNewTestHandlerWithRegionalThresholdDeps(
		t,
		stubRegionalStockService{},
		&stubRegionalDistributionService{},
		&stubRegionalThresholdService{
			settings: []reference.ThresholdSetting{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ThresholdQuantity: &quantity},
			},
		},
	)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/thresholds", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, ">Пороговые остатки<") {
		t.Fatalf("regional thresholds page missing heading: %s", body)
	}
	if !strings.Contains(body, "Настройки применяются только к вашему региональному штабу.") {
		t.Fatalf("regional thresholds page missing headquarters scope explanation: %s", body)
	}
	if !strings.Contains(body, `value="6"`) {
		t.Fatalf("regional thresholds page missing current threshold value: %s", body)
	}
}

func TestRegionalThresholdsSaveRedirectsWithSuccess(t *testing.T) {
	thresholdService := &stubRegionalThresholdService{
		settings: []reference.ThresholdSetting{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg"},
		},
	}
	handler := mustNewTestHandlerWithRegionalThresholdDeps(
		t,
		stubRegionalStockService{},
		&stubRegionalDistributionService{},
		thresholdService,
	)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/thresholds",
		strings.NewReader(url.Values{
			"category_id":        {"10"},
			"threshold_quantity": {"6"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/regional/thresholds?saved=1" {
		t.Fatalf("ServeHTTP() redirect = %q, want %q", location, "/regional/thresholds?saved=1")
	}
	if thresholdService.replacedHQID != 7 {
		t.Fatalf("ReplaceThresholds() headquarters = %d, want 7", thresholdService.replacedHQID)
	}
	if len(thresholdService.replacedRows) != 1 || thresholdService.replacedRows[0].Quantity == nil || *thresholdService.replacedRows[0].Quantity != 6 {
		t.Fatalf("ReplaceThresholds() rows = %+v, want threshold 6", thresholdService.replacedRows)
	}
}

func TestRegionalThresholdsRejectNegativeValuesWithRussianValidation(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalThresholdDeps(
		t,
		stubRegionalStockService{},
		&stubRegionalDistributionService{},
		&stubRegionalThresholdService{
			settings: []reference.ThresholdSetting{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg"},
			},
		},
	)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/thresholds",
		strings.NewReader(url.Values{
			"category_id":        {"10"},
			"threshold_quantity": {"-1"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Порог остатка должен быть целым числом 0 или больше.") {
		t.Fatalf("regional thresholds validation missing russian message: %s", response.Body.String())
	}
}

func TestRegionalStockPageShowsVisibleLowStockState(t *testing.T) {
	quantity := int64(6)
	handler := mustNewTestHandlerWithRegionalThresholdDeps(
		t,
		stubRegionalStockService{
			rows: []inventory.RegionalStockRow{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 4, ThresholdQuantity: &quantity, LowStockBreached: true},
			},
		},
		&stubRegionalDistributionService{},
		&stubRegionalThresholdService{},
	)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/stock", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Низкий остаток") {
		t.Fatalf("regional stock page missing visible low-stock state: %s", response.Body.String())
	}
}

func TestRegionalDistributionRedirectCarriesAlertWarningWithoutRollbackHint(t *testing.T) {
	distributionService := &stubRegionalDistributionService{
		result: distribution.CreateDistributionResult{
			DistributionID:    501,
			LowStockTriggered: true,
			NotificationReport: distribution.LowStockNotificationReport{
				FailedDelivery: 1,
			},
		},
	}
	handler := mustNewTestHandlerWithRegionalThresholdDeps(
		t,
		stubRegionalStockService{
			rows: []inventory.RegionalStockRow{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 10},
			},
		},
		distributionService,
		&stubRegionalThresholdService{},
	)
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
	if location := response.Header().Get("Location"); location != "/regional/stock?distributed=1&low_stock=1&alert=warning" {
		t.Fatalf("ServeHTTP() redirect = %q, want low-stock warning redirect", location)
	}
}
