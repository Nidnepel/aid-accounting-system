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
	line := command.Lines[0]
	s.stock.rows = append(s.stock.rows, inventory.CentralStockRow{
		CategoryID:    line.CategoryID,
		CategoryName:  "Rice",
		UnitOfMeasure: "kg",
		Quantity:      line.Quantity,
	})

	return logistics.RegisterIntakeResult{IntakeID: 501}, nil
}

type singleCategoryCatalog struct{}

func (singleCategoryCatalog) ListCategories(_ context.Context) ([]reference.Category, error) {
	return []reference.Category{
		{ID: 10, Name: "Rice", UnitOfMeasure: "kg"},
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
			"category_id": {"10"},
			"quantity":    {"25"},
		}.Encode()),
	)
	confirmRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmResponse, confirmRequest)

	if confirmResponse.Code != http.StatusOK {
		t.Fatalf("confirmation status = %d, want %d", confirmResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmResponse.Body.String(), "Confirm central intake") {
		t.Fatalf("confirmation body missing heading: %s", confirmResponse.Body.String())
	}

	finalizeResponse := httptest.NewRecorder()
	finalizeRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/intake",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"25"},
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
	if !strings.Contains(body, "Intake registered and stock refreshed.") {
		t.Fatalf("stock page missing success message: %s", body)
	}
	if !strings.Contains(body, "Rice") || !strings.Contains(body, "25") {
		t.Fatalf("stock page missing updated row: %s", body)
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
		SessionManager:  access.NewSessionManager(),
		CentralStock:    stock,
		IntakeService:   &mutableIntakeService{stock: stock},
		CategoryCatalog: singleCategoryCatalog{},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}
