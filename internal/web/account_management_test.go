package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type emptyRegionalHeadquartersCatalog struct{}
type stubAccountManager struct {
	accounts []access.ManagedAccount
	account  access.ManagedAccount
}

func (emptyRegionalHeadquartersCatalog) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	return nil, nil
}

func (s stubAccountManager) ListAccounts(_ context.Context) ([]access.ManagedAccount, error) {
	if len(s.accounts) == 0 {
		return []access.ManagedAccount{
			{
				ID:               1,
				Login:            "central-admin",
				Role:             access.RoleCentralAdmin,
				HeadquartersID:   1,
				HeadquartersName: "Центральный штаб",
				VKPeerID:         int64Ptr(4815162342),
				IsActive:         true,
				CanDeactivate:    false,
			},
			{
				ID:               7,
				Login:            "regional-admin",
				Role:             access.RoleRegionalAdmin,
				HeadquartersID:   7,
				HeadquartersName: "Региональный штаб 1",
				IsActive:         true,
				CanDeactivate:    true,
			},
		}, nil
	}

	return append([]access.ManagedAccount(nil), s.accounts...), nil
}

func (s stubAccountManager) GetAccount(_ context.Context, id int64) (access.ManagedAccount, error) {
	if s.account.ID != 0 {
		return s.account, nil
	}

	return access.ManagedAccount{
		ID:               id,
		Login:            "central-admin",
		Role:             access.RoleCentralAdmin,
		HeadquartersID:   1,
		HeadquartersName: "Центральный штаб",
		VKPeerID:         int64Ptr(4815162342),
		IsActive:         true,
		CanDeactivate:    false,
	}, nil
}

func (stubAccountManager) CreateAccount(_ context.Context, _ access.CreateAccountInput) (access.ManagedAccount, error) {
	return access.ManagedAccount{}, nil
}

func (stubAccountManager) UpdateAccount(_ context.Context, _ access.UpdateAccountInput) (access.ManagedAccount, error) {
	return access.ManagedAccount{}, nil
}

func TestAccountManagementListShowsTableAndSeparateCreateActions(t *testing.T) {
	handler := mustNewAccountManagementHandler(t, stubRegionalHeadquartersCatalog{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/accounts", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Управление аккаунтами") {
		t.Fatalf("page missing heading: %s", body)
	}
	if !strings.Contains(body, "<th>Логин</th>") || !strings.Contains(body, "<th>Роль</th>") || !strings.Contains(body, "<th>Штаб</th>") {
		t.Fatalf("page missing account table headers: %s", body)
	}
	if !strings.Contains(body, "/central/accounts/new/central") {
		t.Fatalf("page missing central-admin create action: %s", body)
	}
	if !strings.Contains(body, "/central/accounts/new/regional") {
		t.Fatalf("page missing regional-admin create action: %s", body)
	}
}

func TestRegionalAccountCreatePageShowsBlockedStateWithoutRegionalHeadquarters(t *testing.T) {
	handler := mustNewAccountManagementHandler(t, emptyRegionalHeadquartersCatalog{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/accounts/new/regional", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Сначала добавьте хотя бы один региональный штаб.") {
		t.Fatalf("page missing blocked-state message: %s", body)
	}
	if strings.Contains(body, "<select") {
		t.Fatalf("blocked page should not render broken regional selector: %s", body)
	}
}

func TestAccountManagementEditPageShowsImmutableFieldsAndSoftDisableSemantics(t *testing.T) {
	handler := mustNewAccountManagementHandler(t, stubRegionalHeadquartersCatalog{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/accounts/1/edit", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Роль") || !strings.Contains(body, "readonly") {
		t.Fatalf("page must show immutable role field: %s", body)
	}
	if !strings.Contains(body, "Штаб") || !strings.Contains(body, "readonly") {
		t.Fatalf("page must show immutable headquarters field: %s", body)
	}
	if !strings.Contains(body, "Аккаунт не удаляется") {
		t.Fatalf("page must explain soft-disable semantics: %s", body)
	}
	if strings.Contains(body, "Восстановить пароль самостоятельно") {
		t.Fatalf("page must not imply self-service password recovery: %s", body)
	}
}

func mustNewAccountManagementHandler(t *testing.T, regionalHQs reference.HeadquartersRepository) http.Handler {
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
			},
		},
		SessionManager:  access.NewSessionManager(),
		CentralStock:    stubCentralStockService{},
		IntakeService:   stubIntakeService{},
		CategoryCatalog: stubCategoryCatalog{},
		RegionalHQs:     regionalHQs,
		HeadquartersManager: &stubHeadquartersManager{
			headquarters: []reference.Headquarters{
				{ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
				{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
			},
		},
		AccountManager:        stubAccountManager{},
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     stubRegionalShipmentService{},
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

func int64Ptr(value int64) *int64 {
	return &value
}
