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

type stubCategoryManager struct {
	categories []reference.Category
	nextID     int64
	listErr    error
	getErr     error
	createErr  error
	updateErr  error
}

func (s *stubCategoryManager) ListCategories(_ context.Context) ([]reference.Category, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}

	rows := make([]reference.Category, 0, len(s.categories))
	for _, category := range s.categories {
		rows = append(rows, category)
	}

	return rows, nil
}

func (s *stubCategoryManager) GetCategory(_ context.Context, id int64) (reference.Category, error) {
	if s.getErr != nil {
		return reference.Category{}, s.getErr
	}

	for _, category := range s.categories {
		if category.ID == id {
			return category, nil
		}
	}

	return reference.Category{}, reference.ErrCategoryNotFound
}

func (s *stubCategoryManager) CreateCategory(_ context.Context, input reference.CreateCategoryInput) (reference.Category, error) {
	if s.createErr != nil {
		return reference.Category{}, s.createErr
	}

	for _, category := range s.categories {
		if category.Name == input.Name {
			return reference.Category{}, reference.ErrCategoryNameExists
		}
	}

	if s.nextID == 0 {
		s.nextID = 100
	}

	category := reference.Category{
		ID:            s.nextID,
		Name:          input.Name,
		UnitOfMeasure: input.UnitOfMeasure,
	}
	s.nextID++
	s.categories = append(s.categories, category)

	return category, nil
}

func (s *stubCategoryManager) UpdateCategory(_ context.Context, input reference.UpdateCategoryInput) (reference.Category, error) {
	if s.updateErr != nil {
		return reference.Category{}, s.updateErr
	}

	for _, category := range s.categories {
		if category.ID != input.ID && category.Name == input.Name {
			return reference.Category{}, reference.ErrCategoryNameExists
		}
	}

	for idx := range s.categories {
		if s.categories[idx].ID == input.ID {
			s.categories[idx].Name = input.Name
			return s.categories[idx], nil
		}
	}

	return reference.Category{}, reference.ErrCategoryNotFound
}

func TestCategoryManagementListShowsEmptyStateAndPrimaryAction(t *testing.T) {
	manager := &stubCategoryManager{}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/reference/categories", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Справочник категорий") {
		t.Fatalf("page missing heading: %s", body)
	}
	if !strings.Contains(body, "Добавить категорию") {
		t.Fatalf("page missing create action: %s", body)
	}
	if !strings.Contains(body, "Пока не настроена ни одна категория помощи.") {
		t.Fatalf("page missing empty state: %s", body)
	}
	if strings.Contains(body, "Справочник штабов") {
		t.Fatalf("category page should not render headquarters-management content: %s", body)
	}
}

func TestCategoryManagementCreateShowsValidationAndPreservesInput(t *testing.T) {
	manager := &stubCategoryManager{}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/categories/new",
		strings.NewReader(url.Values{
			"name": {"Подгузники"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(body, "Укажите единицу измерения.") {
		t.Fatalf("page missing validation error: %s", body)
	}
	if !strings.Contains(body, `value="Подгузники"`) {
		t.Fatalf("page did not preserve entered name: %s", body)
	}
}

func TestCategoryManagementCreateShowsDuplicateNameError(t *testing.T) {
	manager := &stubCategoryManager{
		categories: []reference.Category{
			{ID: 41, Name: "Подгузники", UnitOfMeasure: "упак."},
		},
	}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/categories/new",
		strings.NewReader(url.Values{
			"name":            {"Подгузники"},
			"unit_of_measure": {"упак."},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(response.Body.String(), "Категория с таким названием уже существует.") {
		t.Fatalf("page missing duplicate-name error: %s", response.Body.String())
	}
}

func TestCategoryManagementCreateRedirectsAndCategoryBecomesUsableInIntake(t *testing.T) {
	manager := &stubCategoryManager{
		categories: []reference.Category{
			{ID: 10, Name: "Рис", UnitOfMeasure: "кг"},
		},
		nextID: 11,
	}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	createResponse := httptest.NewRecorder()
	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/categories/new",
		strings.NewReader(url.Values{
			"name":            {"Подгузники"},
			"unit_of_measure": {"упак."},
		}.Encode()),
	)
	createRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRequest.AddCookie(sessionCookie)

	handler.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusSeeOther {
		t.Fatalf("create status = %d, want %d", createResponse.Code, http.StatusSeeOther)
	}
	if location := createResponse.Header().Get("Location"); location != "/central/reference/categories?created=1" {
		t.Fatalf("create redirect = %q, want %q", location, "/central/reference/categories?created=1")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, createResponse.Header().Get("Location"), nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	listBody := listResponse.Body.String()
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listBody, "Категория добавлена.") {
		t.Fatalf("list missing success banner: %s", listBody)
	}
	if !strings.Contains(listBody, "Подгузники") || !strings.Contains(listBody, "упак.") {
		t.Fatalf("list missing created category: %s", listBody)
	}

	intakeResponse := httptest.NewRecorder()
	intakeRequest := httptest.NewRequest(http.MethodGet, "/central/intake", nil)
	intakeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(intakeResponse, intakeRequest)

	if intakeResponse.Code != http.StatusOK {
		t.Fatalf("intake status = %d, want %d", intakeResponse.Code, http.StatusOK)
	}
	if !strings.Contains(intakeResponse.Body.String(), "Подгузники (упак.)") {
		t.Fatalf("new category is not selectable in intake flow: %s", intakeResponse.Body.String())
	}
}

func TestCategoryManagementEditShowsImmutableUnitAndUpdatesName(t *testing.T) {
	manager := &stubCategoryManager{
		categories: []reference.Category{
			{ID: 41, Name: "Подгузники", UnitOfMeasure: "упак."},
		},
	}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	editPageResponse := httptest.NewRecorder()
	editPageRequest := httptest.NewRequest(http.MethodGet, "/central/reference/categories/41/edit", nil)
	editPageRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(editPageResponse, editPageRequest)

	editBody := editPageResponse.Body.String()
	if editPageResponse.Code != http.StatusOK {
		t.Fatalf("edit page status = %d, want %d", editPageResponse.Code, http.StatusOK)
	}
	if !strings.Contains(editBody, "Единица измерения") || !strings.Contains(editBody, `value="упак."`) {
		t.Fatalf("edit page missing immutable unit field: %s", editBody)
	}
	if strings.Contains(editBody, `name="unit_of_measure"`) {
		t.Fatalf("edit page unexpectedly allows unit mutation: %s", editBody)
	}

	editSubmitResponse := httptest.NewRecorder()
	editSubmitRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/categories/41/edit",
		strings.NewReader(url.Values{
			"name": {"Подгузники детские"},
		}.Encode()),
	)
	editSubmitRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	editSubmitRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(editSubmitResponse, editSubmitRequest)

	if editSubmitResponse.Code != http.StatusSeeOther {
		t.Fatalf("edit submit status = %d, want %d", editSubmitResponse.Code, http.StatusSeeOther)
	}
	if location := editSubmitResponse.Header().Get("Location"); location != "/central/reference/categories?updated=1" {
		t.Fatalf("edit redirect = %q, want %q", location, "/central/reference/categories?updated=1")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, editSubmitResponse.Header().Get("Location"), nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("updated list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listResponse.Body.String(), "Категория обновлена.") {
		t.Fatalf("updated list missing success banner: %s", listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), "Подгузники детские") {
		t.Fatalf("updated list missing renamed category: %s", listResponse.Body.String())
	}
}

func TestCategoryManagementListShowsSystemErrorInRussian(t *testing.T) {
	manager := &stubCategoryManager{listErr: errors.New("storage down")}
	handler := mustNewCategoryManagementHandler(t, manager)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/reference/categories", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if !strings.Contains(response.Body.String(), "Не удалось загрузить справочник категорий.") {
		t.Fatalf("page missing Russian system error: %s", response.Body.String())
	}
}

func mustNewCategoryManagementHandler(t *testing.T, manager *stubCategoryManager) http.Handler {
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
		CategoryCatalog:       manager,
		CategoryManager:       manager,
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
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
