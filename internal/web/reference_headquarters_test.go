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
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type stubHeadquartersManager struct {
	headquarters []reference.Headquarters
	nextID       int64
	listErr      error
	getErr       error
	createErr    error
	updateErr    error
}

func (s *stubHeadquartersManager) ListHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}

	rows := make([]reference.Headquarters, 0, len(s.headquarters))
	for _, headquarters := range s.headquarters {
		rows = append(rows, headquarters)
	}

	return rows, nil
}

func (s *stubHeadquartersManager) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}

	rows := make([]reference.Headquarters, 0, len(s.headquarters))
	for _, headquarters := range s.headquarters {
		if headquarters.Kind == "regional" {
			rows = append(rows, headquarters)
		}
	}

	return rows, nil
}

func (s *stubHeadquartersManager) GetHeadquarters(_ context.Context, id int64) (reference.Headquarters, error) {
	if s.getErr != nil {
		return reference.Headquarters{}, s.getErr
	}

	for _, headquarters := range s.headquarters {
		if headquarters.ID == id {
			return headquarters, nil
		}
	}

	return reference.Headquarters{}, reference.ErrHeadquartersNotFound
}

func (s *stubHeadquartersManager) CreateHeadquarters(_ context.Context, input reference.CreateHeadquartersInput) (reference.Headquarters, error) {
	if s.createErr != nil {
		return reference.Headquarters{}, s.createErr
	}

	for _, headquarters := range s.headquarters {
		if headquarters.Code == input.Code {
			return reference.Headquarters{}, reference.ErrHeadquartersCodeExists
		}
	}

	if s.nextID == 0 {
		s.nextID = 20
	}

	headquarters := reference.Headquarters{
		ID:   s.nextID,
		Name: input.Name,
		Code: input.Code,
		Kind: "regional",
	}
	s.nextID++
	s.headquarters = append(s.headquarters, headquarters)

	return headquarters, nil
}

func (s *stubHeadquartersManager) UpdateHeadquarters(_ context.Context, input reference.UpdateHeadquartersInput) (reference.Headquarters, error) {
	if s.updateErr != nil {
		return reference.Headquarters{}, s.updateErr
	}

	for _, headquarters := range s.headquarters {
		if headquarters.ID != input.ID && headquarters.Code == input.Code {
			return reference.Headquarters{}, reference.ErrHeadquartersCodeExists
		}
	}

	for idx := range s.headquarters {
		if s.headquarters[idx].ID == input.ID {
			s.headquarters[idx].Name = input.Name
			s.headquarters[idx].Code = input.Code
			return s.headquarters[idx], nil
		}
	}

	return reference.Headquarters{}, reference.ErrHeadquartersNotFound
}

func TestHeadquartersManagementListShowsTableAndPrimaryAction(t *testing.T) {
	manager := &stubHeadquartersManager{
		headquarters: []reference.Headquarters{
			{ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
			{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
	}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/reference/headquarters", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Справочник штабов") {
		t.Fatalf("page missing heading: %s", body)
	}
	if !strings.Contains(body, "Добавить штаб") {
		t.Fatalf("page missing create action: %s", body)
	}
	if !strings.Contains(body, "<th>Название</th>") || !strings.Contains(body, "<th>Код</th>") || !strings.Contains(body, "<th>Тип</th>") {
		t.Fatalf("page missing table headers: %s", body)
	}
	if !strings.Contains(body, "Центральный штаб") || !strings.Contains(body, "Региональный штаб 1") {
		t.Fatalf("page missing headquarters rows: %s", body)
	}
}

func TestHeadquartersManagementCreateShowsValidationAndPreservesInput(t *testing.T) {
	manager := &stubHeadquartersManager{}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/headquarters/new",
		strings.NewReader(url.Values{
			"name": {"Штаб Восток"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(body, "Укажите код штаба.") {
		t.Fatalf("page missing validation error: %s", body)
	}
	if !strings.Contains(body, `value="Штаб Восток"`) {
		t.Fatalf("page did not preserve entered name: %s", body)
	}
}

func TestHeadquartersManagementCreateShowsDuplicateCodeError(t *testing.T) {
	manager := &stubHeadquartersManager{
		headquarters: []reference.Headquarters{
			{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
	}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/headquarters/new",
		strings.NewReader(url.Values{
			"name": {"Штаб Восток"},
			"code": {"regional-hq-1"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(response.Body.String(), "Штаб с таким кодом уже существует.") {
		t.Fatalf("page missing duplicate-code error: %s", response.Body.String())
	}
}

func TestHeadquartersManagementCreateRedirectsAndHeadquartersBecomesUsableInShipmentFlow(t *testing.T) {
	manager := &stubHeadquartersManager{
		headquarters: []reference.Headquarters{
			{ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
			{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
		nextID: 8,
	}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	createResponse := httptest.NewRecorder()
	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/headquarters/new",
		strings.NewReader(url.Values{
			"name": {"Штаб Восток"},
			"code": {"regional-east"},
		}.Encode()),
	)
	createRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRequest.AddCookie(sessionCookie)

	handler.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusSeeOther {
		t.Fatalf("create status = %d, want %d", createResponse.Code, http.StatusSeeOther)
	}
	if location := createResponse.Header().Get("Location"); location != "/central/reference/headquarters?created=1" {
		t.Fatalf("create redirect = %q, want %q", location, "/central/reference/headquarters?created=1")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, createResponse.Header().Get("Location"), nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	listBody := listResponse.Body.String()
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listBody, "Штаб добавлен.") {
		t.Fatalf("list missing success banner: %s", listBody)
	}
	if !strings.Contains(listBody, "Штаб Восток") || !strings.Contains(listBody, "regional-east") {
		t.Fatalf("list missing created headquarters: %s", listBody)
	}

	shipmentResponse := httptest.NewRecorder()
	shipmentRequest := httptest.NewRequest(http.MethodGet, "/central/shipments/new", nil)
	shipmentRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(shipmentResponse, shipmentRequest)

	if shipmentResponse.Code != http.StatusOK {
		t.Fatalf("shipment form status = %d, want %d", shipmentResponse.Code, http.StatusOK)
	}
	if !strings.Contains(shipmentResponse.Body.String(), "Штаб Восток") {
		t.Fatalf("new headquarters is not selectable in shipment flow: %s", shipmentResponse.Body.String())
	}
}

func TestHeadquartersManagementEditShowsImmutableKindAndUpdatesFields(t *testing.T) {
	manager := &stubHeadquartersManager{
		headquarters: []reference.Headquarters{
			{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
		},
	}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	editPageResponse := httptest.NewRecorder()
	editPageRequest := httptest.NewRequest(http.MethodGet, "/central/reference/headquarters/7/edit", nil)
	editPageRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(editPageResponse, editPageRequest)

	editBody := editPageResponse.Body.String()
	if editPageResponse.Code != http.StatusOK {
		t.Fatalf("edit page status = %d, want %d", editPageResponse.Code, http.StatusOK)
	}
	if !strings.Contains(editBody, "Тип штаба") || !strings.Contains(editBody, `value="Региональный"`) {
		t.Fatalf("edit page missing immutable kind field: %s", editBody)
	}
	if strings.Contains(editBody, `name="kind"`) {
		t.Fatalf("edit page unexpectedly allows kind mutation: %s", editBody)
	}

	editSubmitResponse := httptest.NewRecorder()
	editSubmitRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/headquarters/7/edit",
		strings.NewReader(url.Values{
			"name": {"Штаб Восток"},
			"code": {"regional-east"},
		}.Encode()),
	)
	editSubmitRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	editSubmitRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(editSubmitResponse, editSubmitRequest)

	if editSubmitResponse.Code != http.StatusSeeOther {
		t.Fatalf("edit submit status = %d, want %d", editSubmitResponse.Code, http.StatusSeeOther)
	}
	if location := editSubmitResponse.Header().Get("Location"); location != "/central/reference/headquarters?updated=1" {
		t.Fatalf("edit redirect = %q, want %q", location, "/central/reference/headquarters?updated=1")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, editSubmitResponse.Header().Get("Location"), nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("updated list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listResponse.Body.String(), "Штаб обновлён.") {
		t.Fatalf("updated list missing success banner: %s", listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), "Штаб Восток") || !strings.Contains(listResponse.Body.String(), "regional-east") {
		t.Fatalf("updated list missing edited headquarters: %s", listResponse.Body.String())
	}
}

func TestHeadquartersManagementListShowsSystemErrorInRussian(t *testing.T) {
	manager := &stubHeadquartersManager{listErr: errors.New("storage down")}
	handler := mustNewHeadquartersManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/reference/headquarters", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if !strings.Contains(response.Body.String(), "Не удалось загрузить справочник штабов.") {
		t.Fatalf("page missing Russian system error: %s", response.Body.String())
	}
}

func mustNewHeadquartersManagementHandler(t *testing.T, manager *stubHeadquartersManager) http.Handler {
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
		SessionManager:        access.NewSessionManager(),
		CentralStock:          stubCentralStockService{},
		IntakeService:         stubIntakeService{},
		CategoryCatalog:       stubCategoryCatalog{},
		RegionalHQs:           manager,
		HeadquartersManager:   manager,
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
