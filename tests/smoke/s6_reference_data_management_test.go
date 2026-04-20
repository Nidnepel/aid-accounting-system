package smoke

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type s6SmokeCategoryManager struct {
	categories []reference.Category
	nextID     int64
}

func (s *s6SmokeCategoryManager) ListCategories(_ context.Context) ([]reference.Category, error) {
	rows := make([]reference.Category, 0, len(s.categories))
	for _, category := range s.categories {
		rows = append(rows, category)
	}

	return rows, nil
}

func (s *s6SmokeCategoryManager) GetCategory(_ context.Context, id int64) (reference.Category, error) {
	for _, category := range s.categories {
		if category.ID == id {
			return category, nil
		}
	}

	return reference.Category{}, reference.ErrCategoryNotFound
}

func (s *s6SmokeCategoryManager) CreateCategory(_ context.Context, input reference.CreateCategoryInput) (reference.Category, error) {
	for _, category := range s.categories {
		if category.Name == input.Name {
			return reference.Category{}, reference.ErrCategoryNameExists
		}
	}

	if s.nextID == 0 {
		s.nextID = 20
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

func (s *s6SmokeCategoryManager) UpdateCategory(_ context.Context, input reference.UpdateCategoryInput) (reference.Category, error) {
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

type s6SmokeHeadquartersManager struct {
	headquarters []reference.Headquarters
	nextID       int64
}

func (s *s6SmokeHeadquartersManager) ListHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	rows := make([]reference.Headquarters, 0, len(s.headquarters))
	for _, headquarters := range s.headquarters {
		rows = append(rows, headquarters)
	}

	return rows, nil
}

func (s *s6SmokeHeadquartersManager) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	rows := make([]reference.Headquarters, 0, len(s.headquarters))
	for _, headquarters := range s.headquarters {
		if headquarters.Kind == "regional" {
			rows = append(rows, headquarters)
		}
	}

	return rows, nil
}

func (s *s6SmokeHeadquartersManager) GetHeadquarters(_ context.Context, id int64) (reference.Headquarters, error) {
	for _, headquarters := range s.headquarters {
		if headquarters.ID == id {
			return headquarters, nil
		}
	}

	return reference.Headquarters{}, reference.ErrHeadquartersNotFound
}

func (s *s6SmokeHeadquartersManager) CreateHeadquarters(_ context.Context, input reference.CreateHeadquartersInput) (reference.Headquarters, error) {
	for _, headquarters := range s.headquarters {
		if headquarters.Code == input.Code {
			return reference.Headquarters{}, reference.ErrHeadquartersCodeExists
		}
	}

	if s.nextID == 0 {
		s.nextID = 30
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

func (s *s6SmokeHeadquartersManager) UpdateHeadquarters(_ context.Context, input reference.UpdateHeadquartersInput) (reference.Headquarters, error) {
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

type s6SmokeIntakeService struct {
	categories *s6SmokeCategoryManager
	stock      *mutableCentralStockService
}

func (s *s6SmokeIntakeService) RegisterIntake(_ context.Context, command logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error) {
	for _, line := range command.Lines {
		category, err := s.categories.GetCategory(context.Background(), line.CategoryID)
		if err != nil {
			return logistics.RegisterIntakeResult{}, err
		}

		updated := false
		for idx := range s.stock.rows {
			if s.stock.rows[idx].CategoryID == line.CategoryID {
				s.stock.rows[idx].Quantity += line.Quantity
				updated = true
				break
			}
		}
		if !updated {
			s.stock.rows = append(s.stock.rows, inventory.CentralStockRow{
				CategoryID:    category.ID,
				CategoryName:  category.Name,
				UnitOfMeasure: category.UnitOfMeasure,
				Quantity:      line.Quantity,
			})
		}
	}

	return logistics.RegisterIntakeResult{IntakeID: 801}, nil
}

type s6SmokeShipmentService struct {
	stock        *mutableCentralStockService
	categories   *s6SmokeCategoryManager
	headquarters *s6SmokeHeadquartersManager
	nextID       int64
	pending      []logistics.PendingShipment
	detailsByID  map[int64]logistics.ShipmentDetail
}

func (s *s6SmokeShipmentService) CreateShipment(_ context.Context, command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error) {
	if len(command.Lines) == 0 {
		return logistics.CreateShipmentResult{}, logistics.ErrInvalidShipment
	}

	headquarters, err := s.headquarters.GetHeadquarters(context.Background(), command.DestinationHeadquartersID)
	if err != nil {
		return logistics.CreateShipmentResult{}, logistics.ErrInvalidShipment
	}

	for _, line := range command.Lines {
		found := false
		for idx := range s.stock.rows {
			if s.stock.rows[idx].CategoryID != line.CategoryID {
				continue
			}
			found = true
			if s.stock.rows[idx].Quantity < line.Quantity {
				return logistics.CreateShipmentResult{}, logistics.ErrInsufficientStock
			}
			s.stock.rows[idx].Quantity -= line.Quantity
		}
		if !found {
			return logistics.CreateShipmentResult{}, logistics.ErrInsufficientStock
		}
	}

	if s.nextID == 0 {
		s.nextID = 901
	}
	if s.detailsByID == nil {
		s.detailsByID = make(map[int64]logistics.ShipmentDetail)
	}

	detail := logistics.ShipmentDetail{
		ID:                          s.nextID,
		OriginHeadquartersID:        command.OriginHeadquartersID,
		DestinationHeadquartersID:   command.DestinationHeadquartersID,
		DestinationHeadquartersName: headquarters.Name,
		Status:                      logistics.ShipmentStatusPending,
		CreatedAt:                   time.Now(),
		Lines:                       make([]logistics.ShipmentDetailLine, 0, len(command.Lines)),
	}
	for _, line := range command.Lines {
		category, err := s.categories.GetCategory(context.Background(), line.CategoryID)
		if err != nil {
			return logistics.CreateShipmentResult{}, logistics.ErrInvalidShipment
		}
		detail.Lines = append(detail.Lines, logistics.ShipmentDetailLine{
			CategoryID:    category.ID,
			CategoryName:  category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
			Quantity:      line.Quantity,
		})
	}

	s.pending = append(s.pending, logistics.PendingShipment{
		ID:                          s.nextID,
		DestinationHeadquartersID:   headquarters.ID,
		DestinationHeadquartersName: headquarters.Name,
		Status:                      logistics.ShipmentStatusPending,
		TotalLines:                  len(detail.Lines),
		CreatedAt:                   detail.CreatedAt,
	})
	s.detailsByID[s.nextID] = detail

	result := logistics.CreateShipmentResult{ShipmentID: s.nextID}
	s.nextID++
	return result, nil
}

func (s *s6SmokeShipmentService) PendingShipments(_ context.Context, _ int64) ([]logistics.PendingShipment, error) {
	return append([]logistics.PendingShipment(nil), s.pending...), nil
}

func (s *s6SmokeShipmentService) ShipmentDetail(_ context.Context, shipmentID, _ int64) (logistics.ShipmentDetail, error) {
	return s.detailsByID[shipmentID], nil
}

func TestS6ReferenceDataManagementSmoke(t *testing.T) {
	categories := &s6SmokeCategoryManager{}
	headquarters := &s6SmokeHeadquartersManager{
		headquarters: []reference.Headquarters{
			{ID: 1, Name: "Центральный штаб", Code: "central-hq", Kind: "central"},
		},
		nextID: 7,
	}
	stock := &mutableCentralStockService{}
	shipments := &s6SmokeShipmentService{
		stock:        stock,
		categories:   categories,
		headquarters: headquarters,
	}
	handler := mustNewS6SmokeHandler(t, categories, headquarters, stock, shipments)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	createCategoryResponse := httptest.NewRecorder()
	createCategoryRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/categories/new",
		strings.NewReader(url.Values{
			"name":            {"Подгузники"},
			"unit_of_measure": {"упак."},
		}.Encode()),
	)
	createCategoryRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createCategoryRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(createCategoryResponse, createCategoryRequest)

	if createCategoryResponse.Code != http.StatusSeeOther {
		t.Fatalf("create category status = %d, want %d", createCategoryResponse.Code, http.StatusSeeOther)
	}
	if location := createCategoryResponse.Header().Get("Location"); location != "/central/reference/categories?created=1" {
		t.Fatalf("create category redirect = %q, want %q", location, "/central/reference/categories?created=1")
	}
	if len(categories.categories) != 1 {
		t.Fatalf("created categories = %d, want 1", len(categories.categories))
	}
	createdCategory := categories.categories[0]

	confirmIntakeResponse := httptest.NewRecorder()
	confirmIntakeRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {strconvFormat(createdCategory.ID)},
			"quantity":    {"12"},
		}.Encode()),
	)
	confirmIntakeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmIntakeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmIntakeResponse, confirmIntakeRequest)

	if confirmIntakeResponse.Code != http.StatusOK {
		t.Fatalf("intake confirmation status = %d, want %d", confirmIntakeResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmIntakeResponse.Body.String(), "Подгузники") || !strings.Contains(confirmIntakeResponse.Body.String(), "упак.") {
		t.Fatalf("intake confirmation missing created category: %s", confirmIntakeResponse.Body.String())
	}

	finalizeIntakeResponse := httptest.NewRecorder()
	finalizeIntakeRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {strconvFormat(createdCategory.ID)},
			"quantity":    {"12"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	finalizeIntakeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeIntakeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeIntakeResponse, finalizeIntakeRequest)

	if finalizeIntakeResponse.Code != http.StatusSeeOther {
		t.Fatalf("finalize intake status = %d, want %d", finalizeIntakeResponse.Code, http.StatusSeeOther)
	}

	stockResponse := httptest.NewRecorder()
	stockRequest := httptest.NewRequest(http.MethodGet, "/central/stock?intake=created", nil)
	stockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(stockResponse, stockRequest)

	if stockResponse.Code != http.StatusOK {
		t.Fatalf("stock status = %d, want %d", stockResponse.Code, http.StatusOK)
	}
	if !strings.Contains(stockResponse.Body.String(), "Подгузники") || !strings.Contains(stockResponse.Body.String(), ">12<") {
		t.Fatalf("stock page missing intake result for created category: %s", stockResponse.Body.String())
	}

	createHeadquartersResponse := httptest.NewRecorder()
	createHeadquartersRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/reference/headquarters/new",
		strings.NewReader(url.Values{
			"name": {"Штаб Восток"},
			"code": {"regional-east"},
		}.Encode()),
	)
	createHeadquartersRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createHeadquartersRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(createHeadquartersResponse, createHeadquartersRequest)

	if createHeadquartersResponse.Code != http.StatusSeeOther {
		t.Fatalf("create headquarters status = %d, want %d", createHeadquartersResponse.Code, http.StatusSeeOther)
	}
	if len(headquarters.headquarters) != 2 {
		t.Fatalf("headquarters count = %d, want 2", len(headquarters.headquarters))
	}
	createdHeadquarters := headquarters.headquarters[1]

	shipmentFormResponse := httptest.NewRecorder()
	shipmentFormRequest := httptest.NewRequest(http.MethodGet, "/central/shipments/new", nil)
	shipmentFormRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(shipmentFormResponse, shipmentFormRequest)

	if shipmentFormResponse.Code != http.StatusOK {
		t.Fatalf("shipment form status = %d, want %d", shipmentFormResponse.Code, http.StatusOK)
	}
	if !strings.Contains(shipmentFormResponse.Body.String(), "Штаб Восток") {
		t.Fatalf("shipment form missing created headquarters: %s", shipmentFormResponse.Body.String())
	}
	if !strings.Contains(shipmentFormResponse.Body.String(), "Подгузники (упак.)") {
		t.Fatalf("shipment form missing created category: %s", shipmentFormResponse.Body.String())
	}

	confirmShipmentResponse := httptest.NewRecorder()
	confirmShipmentRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/shipments/new",
		strings.NewReader(url.Values{
			"destination_headquarters_id": {strconvFormat(createdHeadquarters.ID)},
			"category_id":                 {strconvFormat(createdCategory.ID)},
			"quantity":                    {"5"},
		}.Encode()),
	)
	confirmShipmentRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmShipmentRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmShipmentResponse, confirmShipmentRequest)

	if confirmShipmentResponse.Code != http.StatusOK {
		t.Fatalf("shipment confirmation status = %d, want %d", confirmShipmentResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmShipmentResponse.Body.String(), "Штаб Восток") || !strings.Contains(confirmShipmentResponse.Body.String(), "Подгузники") {
		t.Fatalf("shipment confirmation missing created reference data: %s", confirmShipmentResponse.Body.String())
	}

	finalizeShipmentResponse := httptest.NewRecorder()
	finalizeShipmentRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/shipments/new",
		strings.NewReader(url.Values{
			"destination_headquarters_id": {strconvFormat(createdHeadquarters.ID)},
			"category_id":                 {strconvFormat(createdCategory.ID)},
			"quantity":                    {"5"},
			"confirm":                     {"yes"},
		}.Encode()),
	)
	finalizeShipmentRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeShipmentRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeShipmentResponse, finalizeShipmentRequest)

	if finalizeShipmentResponse.Code != http.StatusSeeOther {
		t.Fatalf("finalize shipment status = %d, want %d", finalizeShipmentResponse.Code, http.StatusSeeOther)
	}

	detailResponse := httptest.NewRecorder()
	detailRequest := httptest.NewRequest(http.MethodGet, finalizeShipmentResponse.Header().Get("Location"), nil)
	detailRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(detailResponse, detailRequest)

	if detailResponse.Code != http.StatusOK {
		t.Fatalf("shipment detail status = %d, want %d", detailResponse.Code, http.StatusOK)
	}
	if !strings.Contains(detailResponse.Body.String(), "Штаб Восток") || !strings.Contains(detailResponse.Body.String(), "Подгузники") {
		t.Fatalf("shipment detail missing created reference data: %s", detailResponse.Body.String())
	}
}

func mustNewS6SmokeHandler(
	t *testing.T,
	categories *s6SmokeCategoryManager,
	headquarters *s6SmokeHeadquartersManager,
	stock *mutableCentralStockService,
	shipments *s6SmokeShipmentService,
) http.Handler {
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
			},
		},
		SessionManager:        access.NewSessionManager(),
		CentralStock:          stock,
		IntakeService:         &s6SmokeIntakeService{categories: categories, stock: stock},
		CategoryCatalog:       categories,
		CategoryManager:       categories,
		RegionalHQs:           headquarters,
		HeadquartersManager:   headquarters,
		ShipmentService:       shipments,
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

func strconvFormat(value int64) string {
	return strconv.FormatInt(value, 10)
}
