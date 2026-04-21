package smoke

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type mutableCentralStockService struct {
	rows []inventory.CentralStockRow
}

func (s *mutableCentralStockService) CentralStock(_ context.Context, _ int64) ([]inventory.CentralStockRow, error) {
	return append([]inventory.CentralStockRow(nil), s.rows...), nil
}

type mutableIntakeService struct {
	stock *mutableCentralStockService
}

func (s *mutableIntakeService) RegisterIntake(_ context.Context, command logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error) {
	for _, line := range command.Lines {
		row := inventory.CentralStockRow{
			CategoryID:    line.CategoryID,
			CategoryName:  "Rice",
			UnitOfMeasure: "kg",
			Quantity:      line.Quantity,
		}
		if line.CategoryID == 11 {
			row.CategoryName = "Water"
			row.UnitOfMeasure = "bottles"
		}
		s.stock.rows = append(s.stock.rows, row)
	}

	return logistics.RegisterIntakeResult{IntakeID: 501}, nil
}

type smokeCategoryCatalog struct{}

func (smokeCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
		{ID: 11, Name: "Water", UnitOfMeasure: "bottles"},
	}, nil
}

func TestS1CentralIntakeSmoke(t *testing.T) {
	stock := &mutableCentralStockService{}
	handler := mustNewS1SmokeHandler(t, stock)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	confirmResponse := httptest.NewRecorder()
	confirmRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"25", "8"},
		}.Encode()),
	)
	confirmRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmResponse, confirmRequest)

	if confirmResponse.Code != http.StatusOK {
		t.Fatalf("confirmation status = %d, want %d", confirmResponse.Code, http.StatusOK)
	}
	confirmBody := confirmResponse.Body.String()
	if !strings.Contains(confirmBody, "Подтвердите поступление") {
		t.Fatalf("confirmation body missing heading: %s", confirmBody)
	}
	if !strings.Contains(confirmBody, "Water") {
		t.Fatalf("confirmation body missing second intake line: %s", confirmBody)
	}
	if !strings.Contains(confirmBody, `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("confirmation body missing workspace return link: %s", confirmBody)
	}
	if !strings.Contains(confirmBody, "Подтвердить поступление") {
		t.Fatalf("confirmation body missing primary action: %s", confirmBody)
	}

	finalizeResponse := httptest.NewRecorder()
	finalizeRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"25", "8"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	finalizeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeResponse, finalizeRequest)

	if finalizeResponse.Code != http.StatusSeeOther {
		t.Fatalf("finalize status = %d, want %d", finalizeResponse.Code, http.StatusSeeOther)
	}
	if location := finalizeResponse.Header().Get("Location"); location != "/central/stock?intake=created" {
		t.Fatalf("finalize redirect = %q, want %q", location, "/central/stock?intake=created")
	}

	stockResponse := httptest.NewRecorder()
	stockRequest := httptest.NewRequest(http.MethodGet, "/central/stock?intake=created", nil)
	stockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(stockResponse, stockRequest)

	if stockResponse.Code != http.StatusOK {
		t.Fatalf("stock status = %d, want %d", stockResponse.Code, http.StatusOK)
	}
	body := stockResponse.Body.String()
	if !strings.Contains(body, "Поступление сохранено, остатки обновлены.") {
		t.Fatalf("stock page missing success message: %s", body)
	}
	if !strings.Contains(body, `<a class="shell-link" href="/central/">Вернуться на главную</a>`) {
		t.Fatalf("stock page missing workspace return link: %s", body)
	}
	if !strings.Contains(body, "Зарегистрировать поступление") {
		t.Fatalf("stock page missing stock primary action: %s", body)
	}
	if !strings.Contains(body, "Rice") || !strings.Contains(body, "25") {
		t.Fatalf("stock page missing first updated row: %s", body)
	}
	if !strings.Contains(body, "Water") || !strings.Contains(body, "8") {
		t.Fatalf("stock page missing second updated row: %s", body)
	}
	categoryIndex := strings.Index(body, "<th>Категория</th>")
	quantityIndex := strings.Index(body, "<th>Количество</th>")
	unitIndex := strings.Index(body, "<th>Единица измерения</th>")
	if categoryIndex == -1 || quantityIndex == -1 || unitIndex == -1 {
		t.Fatalf("stock page missing russian table headers: %s", body)
	}
	if !(categoryIndex < quantityIndex && quantityIndex < unitIndex) {
		t.Fatalf("stock table headers are out of order: %s", body)
	}
}

func mustNewS1SmokeHandler(t *testing.T, stock *mutableCentralStockService) http.Handler {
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
		IntakeService:         &mutableIntakeService{stock: stock},
		CategoryCatalog:       smokeCategoryCatalog{},
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       stubShipmentService{},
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
