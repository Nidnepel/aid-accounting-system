package smoke

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type s7SmokeCategoryCatalog struct{}

func (s7SmokeCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Рис", UnitOfMeasure: "кг"},
	}, nil
}

type s7SmokeStockService struct{}

func (s7SmokeStockService) CentralStock(_ context.Context, _ int64) ([]inventory.CentralStockRow, error) {
	return nil, nil
}

type s7SmokeIntakeService struct{}

func (s7SmokeIntakeService) RegisterIntake(_ context.Context, _ logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error) {
	return logistics.RegisterIntakeResult{}, nil
}

type s7SmokeShipmentService struct{}

func (s7SmokeShipmentService) CreateShipment(_ context.Context, _ logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error) {
	return logistics.CreateShipmentResult{}, nil
}

func (s7SmokeShipmentService) PendingShipments(_ context.Context, _ int64) ([]logistics.PendingShipment, error) {
	return nil, nil
}

func (s7SmokeShipmentService) ShipmentDetail(_ context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error) {
	return logistics.ShipmentDetail{ID: shipmentID, OriginHeadquartersID: originHeadquartersID}, nil
}

type s7SmokeHeadquartersManager struct {
	rows []reference.Headquarters
}

func (s s7SmokeHeadquartersManager) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	rows := make([]reference.Headquarters, 0)
	for _, headquarters := range s.rows {
		if headquarters.Kind == "regional" {
			rows = append(rows, headquarters)
		}
	}
	return rows, nil
}

func (s s7SmokeHeadquartersManager) ListHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	rows := make([]reference.Headquarters, 0, len(s.rows))
	rows = append(rows, s.rows...)
	return rows, nil
}

func (s s7SmokeHeadquartersManager) GetHeadquarters(_ context.Context, id int64) (reference.Headquarters, error) {
	for _, headquarters := range s.rows {
		if headquarters.ID == id {
			return headquarters, nil
		}
	}
	return reference.Headquarters{}, reference.ErrHeadquartersNotFound
}

func (s s7SmokeHeadquartersManager) CreateHeadquarters(_ context.Context, _ reference.CreateHeadquartersInput) (reference.Headquarters, error) {
	return reference.Headquarters{}, reference.ErrInvalidHeadquarters
}

func (s s7SmokeHeadquartersManager) UpdateHeadquarters(_ context.Context, _ reference.UpdateHeadquartersInput) (reference.Headquarters, error) {
	return reference.Headquarters{}, reference.ErrInvalidHeadquarters
}

type s7SmokeAccountStore struct {
	nextID           int64
	accounts         map[int64]access.UserAccount
	passwordsByLogin map[string]string
	headquartersByID map[int64]reference.Headquarters
}

func newS7SmokeAccountStore(t *testing.T) *s7SmokeAccountStore {
	t.Helper()

	store := &s7SmokeAccountStore{
		nextID:           3,
		accounts:         map[int64]access.UserAccount{},
		passwordsByLogin: map[string]string{},
		headquartersByID: map[int64]reference.Headquarters{
			1: {ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
			7: {ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
	}

	store.mustSeedAccount(t, access.UserAccount{
		ID:             1,
		Login:          "central_admin_demo",
		Role:           access.RoleCentralAdmin,
		HeadquartersID: 1,
		IsActive:       true,
	}, "central-demo-pass")
	store.mustSeedAccount(t, access.UserAccount{
		ID:             2,
		Login:          "regional_admin_demo",
		Role:           access.RoleRegionalAdmin,
		HeadquartersID: 7,
		IsActive:       true,
	}, "regional-demo-pass")

	return store
}

func (s *s7SmokeAccountStore) mustSeedAccount(t *testing.T, account access.UserAccount, password string) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	account.PasswordHash = string(hash)
	s.accounts[account.ID] = account
	s.passwordsByLogin[account.Login] = password
}

func (s *s7SmokeAccountStore) FindByLogin(_ context.Context, login string) (access.UserAccount, error) {
	for _, account := range s.accounts {
		if account.Login == login {
			return account, nil
		}
	}
	return access.UserAccount{}, errors.New("not found")
}

func (s *s7SmokeAccountStore) ListAccounts(_ context.Context) ([]access.UserAccount, error) {
	rows := make([]access.UserAccount, 0, len(s.accounts))
	for _, account := range s.accounts {
		rows = append(rows, account)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Role != rows[j].Role {
			return rows[i].Role == access.RoleCentralAdmin
		}
		return rows[i].ID < rows[j].ID
	})
	return rows, nil
}

func (s *s7SmokeAccountStore) GetAccount(_ context.Context, id int64) (access.UserAccount, error) {
	account, ok := s.accounts[id]
	if !ok {
		return access.UserAccount{}, access.ErrAccountNotFound
	}
	return account, nil
}

func (s *s7SmokeAccountStore) CreateAccount(_ context.Context, login, passwordHash string, role access.Role, headquartersID int64, vkPeerID *int64) (access.UserAccount, error) {
	for _, account := range s.accounts {
		if account.Login == login {
			return access.UserAccount{}, access.ErrAccountLoginExists
		}
	}

	account := access.UserAccount{
		ID:             s.nextID,
		Login:          login,
		PasswordHash:   passwordHash,
		Role:           role,
		HeadquartersID: headquartersID,
		VKPeerID:       vkPeerID,
		IsActive:       true,
	}
	s.nextID++
	s.accounts[account.ID] = account
	return account, nil
}

func (s *s7SmokeAccountStore) UpdateAccount(_ context.Context, id int64, login string, passwordHash *string, vkPeerID *int64, isActive bool) (access.UserAccount, error) {
	account, ok := s.accounts[id]
	if !ok {
		return access.UserAccount{}, access.ErrAccountNotFound
	}
	for _, other := range s.accounts {
		if other.ID != id && other.Login == login {
			return access.UserAccount{}, access.ErrAccountLoginExists
		}
	}
	account.Login = login
	account.VKPeerID = vkPeerID
	account.IsActive = isActive
	if passwordHash != nil {
		account.PasswordHash = *passwordHash
	}
	s.accounts[id] = account
	return account, nil
}

func (s *s7SmokeAccountStore) CountActiveCentralAdmins(_ context.Context) (int, error) {
	count := 0
	for _, account := range s.accounts {
		if account.Role == access.RoleCentralAdmin && account.IsActive {
			count++
		}
	}
	return count, nil
}

func (s *s7SmokeAccountStore) FindCentralHeadquartersID(_ context.Context) (int64, error) {
	for _, headquarters := range s.headquartersByID {
		if headquarters.Kind == "central" {
			return headquarters.ID, nil
		}
	}
	return 0, access.ErrInvalidAccount
}

func (s *s7SmokeAccountStore) RegionalHeadquartersExists(_ context.Context, headquartersID int64) (bool, error) {
	headquarters, ok := s.headquartersByID[headquartersID]
	return ok && headquarters.Kind == "regional", nil
}

func (s *s7SmokeAccountStore) GetHeadquartersName(_ context.Context, headquartersID int64) (string, error) {
	headquarters, ok := s.headquartersByID[headquartersID]
	if !ok {
		return "", access.ErrInvalidAccount
	}
	return headquarters.Name, nil
}

func (s *s7SmokeAccountStore) accountIDByLogin(login string) int64 {
	for id, account := range s.accounts {
		if account.Login == login {
			return id
		}
	}
	return 0
}

func TestS7AdminAccountManagementSmokeFast(t *testing.T) {
	store := newS7SmokeAccountStore(t)
	headquarters := s7SmokeHeadquartersManager{
		rows: []reference.Headquarters{
			{ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
			{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
	}
	accessService := access.NewService(store)
	handler := mustNewS7SmokeHandler(t, accessService, headquarters)
	centralCookie := loginAndReturnCookie(t, handler, "central_admin_demo", "central-demo-pass")

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/central/accounts", nil)
	listRequest.AddCookie(centralCookie)
	handler.ServeHTTP(listResponse, listRequest)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("account list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listResponse.Body.String(), "Управление аккаунтами") {
		t.Fatalf("account list missing heading: %s", listResponse.Body.String())
	}

	createCentralResponse := httptest.NewRecorder()
	createCentralRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/accounts/new/central",
		strings.NewReader(url.Values{
			"login":      {"central_admin_s7"},
			"password":   {"central-pass-2"},
			"vk_peer_id": {"555001"},
		}.Encode()),
	)
	createCentralRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createCentralRequest.AddCookie(centralCookie)
	handler.ServeHTTP(createCentralResponse, createCentralRequest)

	if createCentralResponse.Code != http.StatusSeeOther {
		t.Fatalf("create central status = %d, want %d", createCentralResponse.Code, http.StatusSeeOther)
	}

	createRegionalResponse := httptest.NewRecorder()
	createRegionalRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/accounts/new/regional",
		strings.NewReader(url.Values{
			"login":           {"regional_admin_s7"},
			"password":        {"regional-pass-2"},
			"headquarters_id": {"7"},
		}.Encode()),
	)
	createRegionalRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRegionalRequest.AddCookie(centralCookie)
	handler.ServeHTTP(createRegionalResponse, createRegionalRequest)

	if createRegionalResponse.Code != http.StatusSeeOther {
		t.Fatalf("create regional status = %d, want %d", createRegionalResponse.Code, http.StatusSeeOther)
	}

	editCentralID := store.accountIDByLogin("central_admin_s7")
	updateCentralResponse := httptest.NewRecorder()
	updateCentralRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/accounts/"+strconv.FormatInt(editCentralID, 10)+"/edit",
		strings.NewReader(url.Values{
			"login":     {"central_admin_s7_updated"},
			"password":  {"central-pass-3"},
			"is_active": {"1"},
		}.Encode()),
	)
	updateCentralRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	updateCentralRequest.AddCookie(centralCookie)
	handler.ServeHTTP(updateCentralResponse, updateCentralRequest)

	if updateCentralResponse.Code != http.StatusSeeOther {
		t.Fatalf("update central status = %d, want %d", updateCentralResponse.Code, http.StatusSeeOther)
	}
	if updatedAccount := store.accounts[editCentralID]; updatedAccount.VKPeerID != nil {
		t.Fatalf("expected manual vk_peer_id clear fallback, got %v", *updatedAccount.VKPeerID)
	}

	updatedCentralCookie := loginAndReturnCookie(t, handler, "central_admin_s7_updated", "central-pass-3")
	updatedCentralWorkspaceResponse := httptest.NewRecorder()
	updatedCentralWorkspaceRequest := httptest.NewRequest(http.MethodGet, "/central/accounts", nil)
	updatedCentralWorkspaceRequest.AddCookie(updatedCentralCookie)
	handler.ServeHTTP(updatedCentralWorkspaceResponse, updatedCentralWorkspaceRequest)

	if updatedCentralWorkspaceResponse.Code != http.StatusOK {
		t.Fatalf("updated central account access status = %d, want %d", updatedCentralWorkspaceResponse.Code, http.StatusOK)
	}

	regionalCookie := loginAndReturnCookie(t, handler, "regional_admin_s7", "regional-pass-2")
	regionalWorkspaceResponse := httptest.NewRecorder()
	regionalWorkspaceRequest := httptest.NewRequest(http.MethodGet, "/regional/", nil)
	regionalWorkspaceRequest.AddCookie(regionalCookie)
	handler.ServeHTTP(regionalWorkspaceResponse, regionalWorkspaceRequest)

	if regionalWorkspaceResponse.Code != http.StatusOK {
		t.Fatalf("regional workspace status = %d, want %d", regionalWorkspaceResponse.Code, http.StatusOK)
	}

	deactivateResponse := httptest.NewRecorder()
	deactivateRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/accounts/"+strconv.FormatInt(editCentralID, 10)+"/edit",
		strings.NewReader(url.Values{
			"login": {"central_admin_s7_updated"},
		}.Encode()),
	)
	deactivateRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	deactivateRequest.AddCookie(centralCookie)
	handler.ServeHTTP(deactivateResponse, deactivateRequest)

	if deactivateResponse.Code != http.StatusSeeOther {
		t.Fatalf("deactivate status = %d, want %d", deactivateResponse.Code, http.StatusSeeOther)
	}

	loginDeniedResponse := httptest.NewRecorder()
	loginDeniedRequest := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(url.Values{
			"login":    {"central_admin_s7_updated"},
			"password": {"central-pass-3"},
		}.Encode()),
	)
	loginDeniedRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(loginDeniedResponse, loginDeniedRequest)

	if loginDeniedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("inactive login status = %d, want %d", loginDeniedResponse.Code, http.StatusUnauthorized)
	}
	if !strings.Contains(loginDeniedResponse.Body.String(), "Неверный логин или пароль.") {
		t.Fatalf("inactive login should show auth failure: %s", loginDeniedResponse.Body.String())
	}

	lastActiveEditResponse := httptest.NewRecorder()
	lastActiveEditRequest := httptest.NewRequest(http.MethodGet, "/central/accounts/1/edit", nil)
	lastActiveEditRequest.AddCookie(centralCookie)
	handler.ServeHTTP(lastActiveEditResponse, lastActiveEditRequest)

	if lastActiveEditResponse.Code != http.StatusOK {
		t.Fatalf("last active edit status = %d, want %d", lastActiveEditResponse.Code, http.StatusOK)
	}
	if !strings.Contains(lastActiveEditResponse.Body.String(), "Последний активный центральный администратор должен оставаться активным") {
		t.Fatalf("last active guard explanation missing: %s", lastActiveEditResponse.Body.String())
	}
	if !strings.Contains(lastActiveEditResponse.Body.String(), "disabled") {
		t.Fatalf("last active guard should disable deactivation control: %s", lastActiveEditResponse.Body.String())
	}
}

func mustNewS7SmokeHandler(t *testing.T, accounts *access.Service, headquarters s7SmokeHeadquartersManager) http.Handler {
	t.Helper()

	handler, err := web.NewHandler(web.HandlerDependencies{
		Logger:                slog.New(slog.NewTextHandler(testWriter{t: t}, nil)),
		Authenticator:         accounts,
		SessionManager:        access.NewSessionManager(),
		CentralStock:          s7SmokeStockService{},
		IntakeService:         s7SmokeIntakeService{},
		CategoryCatalog:       s7SmokeCategoryCatalog{},
		RegionalHQs:           headquarters,
		HeadquartersManager:   headquarters,
		AccountManager:        accounts,
		ShipmentService:       s7SmokeShipmentService{},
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
