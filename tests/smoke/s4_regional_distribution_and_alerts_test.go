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
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type s4SmokeState struct {
	rows       []inventory.RegionalStockRow
	thresholds map[int64]*int64
}

func newS4SmokeState() *s4SmokeState {
	return &s4SmokeState{
		rows: []inventory.RegionalStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 9},
			{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottle", Quantity: 5},
		},
		thresholds: map[int64]*int64{},
	}
}

func (s *s4SmokeState) RegionalStock(_ context.Context, headquartersID int64) ([]inventory.RegionalStockRow, error) {
	rows := make([]inventory.RegionalStockRow, 0, len(s.rows))
	indexByCategory := make(map[int64]int, len(s.rows))
	for _, row := range s.rows {
		copyRow := row
		if threshold, ok := s.thresholds[row.CategoryID]; ok && threshold != nil {
			value := *threshold
			copyRow.ThresholdQuantity = &value
			copyRow.LowStockBreached = copyRow.Quantity <= value
		}
		rows = append(rows, copyRow)
		indexByCategory[row.CategoryID] = len(rows) - 1
	}

	for categoryID, threshold := range s.thresholds {
		if threshold == nil {
			continue
		}
		if _, ok := indexByCategory[categoryID]; ok {
			continue
		}
		value := *threshold
		rows = append(rows, inventory.RegionalStockRow{
			CategoryID:        categoryID,
			CategoryName:      categoryNameByID(categoryID),
			UnitOfMeasure:     categoryUnitByID(categoryID),
			Quantity:          0,
			ThresholdQuantity: &value,
			LowStockBreached:  true,
		})
	}

	return rows, nil
}

func (s *s4SmokeState) CreateDistribution(_ context.Context, command distribution.CreateDistributionCommand) (distribution.CreateDistributionResult, error) {
	if command.RegionalHeadquartersID != 7 || command.ActorUserID != 2 || len(command.Lines) == 0 {
		return distribution.CreateDistributionResult{}, distribution.ErrInvalidDistribution
	}

	for _, line := range command.Lines {
		if line.CategoryID <= 0 || line.Quantity <= 0 {
			return distribution.CreateDistributionResult{}, distribution.ErrInvalidDistribution
		}
	}

	indexByCategory := make(map[int64]int, len(s.rows))
	for idx := range s.rows {
		indexByCategory[s.rows[idx].CategoryID] = idx
	}

	for _, line := range command.Lines {
		rowIndex, ok := indexByCategory[line.CategoryID]
		if !ok || s.rows[rowIndex].Quantity < line.Quantity {
			return distribution.CreateDistributionResult{}, distribution.ErrInsufficientStock
		}
	}

	for _, line := range command.Lines {
		rowIndex := indexByCategory[line.CategoryID]
		s.rows[rowIndex].Quantity -= line.Quantity
	}

	result := distribution.CreateDistributionResult{
		DistributionID: 901,
	}
	for _, row := range s.rows {
		threshold := s.thresholds[row.CategoryID]
		if threshold == nil || row.Quantity > *threshold {
			continue
		}

		result.LowStockTriggered = true
		result.NotificationReport = distribution.LowStockNotificationReport{
			FailedDelivery: 1,
		}
		break
	}

	return result, nil
}

func (s *s4SmokeState) ThresholdSettings(_ context.Context, headquartersID int64) ([]reference.ThresholdSetting, error) {
	rows := make([]reference.ThresholdSetting, 0, len(s.rows))
	for _, row := range s.rows {
		rows = append(rows, reference.ThresholdSetting{
			CategoryID:        row.CategoryID,
			CategoryName:      row.CategoryName,
			UnitOfMeasure:     row.UnitOfMeasure,
			ThresholdQuantity: cloneThresholdPointer(s.thresholds[row.CategoryID]),
		})
	}

	return rows, nil
}

func (s *s4SmokeState) ReplaceThresholds(_ context.Context, headquartersID int64, rows []reference.SaveThresholdInput) error {
	next := make(map[int64]*int64, len(rows))
	for _, row := range rows {
		next[row.CategoryID] = cloneThresholdPointer(row.Quantity)
	}
	s.thresholds = next
	return nil
}

func TestS4RegionalDistributionAndAlertsSmoke(t *testing.T) {
	state := newS4SmokeState()
	handler := mustNewS4SmokeHandler(t, state)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	stockResponse := httptest.NewRecorder()
	stockRequest := httptest.NewRequest(http.MethodGet, "/regional/stock", nil)
	stockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(stockResponse, stockRequest)

	if stockResponse.Code != http.StatusOK {
		t.Fatalf("stock status = %d, want %d", stockResponse.Code, http.StatusOK)
	}
	if !strings.Contains(stockResponse.Body.String(), "Остатки регионального штаба") || !strings.Contains(stockResponse.Body.String(), ">9<") {
		t.Fatalf("stock page missing seeded regional stock context: %s", stockResponse.Body.String())
	}

	saveThresholdResponse := httptest.NewRecorder()
	saveThresholdRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/thresholds",
		strings.NewReader(url.Values{
			"category_id":        {"10", "11"},
			"threshold_quantity": {"8", ""},
		}.Encode()),
	)
	saveThresholdRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	saveThresholdRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(saveThresholdResponse, saveThresholdRequest)

	if saveThresholdResponse.Code != http.StatusSeeOther {
		t.Fatalf("save threshold status = %d, want %d", saveThresholdResponse.Code, http.StatusSeeOther)
	}
	if location := saveThresholdResponse.Header().Get("Location"); location != "/regional/thresholds?saved=1" {
		t.Fatalf("save threshold redirect = %q, want %q", location, "/regional/thresholds?saved=1")
	}

	confirmResponse := httptest.NewRecorder()
	confirmRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"2", "0"},
		}.Encode()),
	)
	confirmRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmResponse, confirmRequest)

	if confirmResponse.Code != http.StatusOK {
		t.Fatalf("distribution confirm status = %d, want %d", confirmResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmResponse.Body.String(), "Подтверждение выдачи помощи") {
		t.Fatalf("distribution confirm page missing heading: %s", confirmResponse.Body.String())
	}

	finalizeResponse := httptest.NewRecorder()
	finalizeRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10", "11"},
			"quantity":    {"2", "0"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	finalizeRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeResponse, finalizeRequest)

	if finalizeResponse.Code != http.StatusSeeOther {
		t.Fatalf("distribution finalize status = %d, want %d", finalizeResponse.Code, http.StatusSeeOther)
	}
	if location := finalizeResponse.Header().Get("Location"); location != "/regional/stock?distributed=1&low_stock=1&alert=warning" {
		t.Fatalf("distribution finalize redirect = %q, want low-stock warning redirect", location)
	}

	afterDistributionResponse := httptest.NewRecorder()
	afterDistributionRequest := httptest.NewRequest(http.MethodGet, finalizeResponse.Header().Get("Location"), nil)
	afterDistributionRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(afterDistributionResponse, afterDistributionRequest)

	if afterDistributionResponse.Code != http.StatusOK {
		t.Fatalf("post-distribution stock status = %d, want %d", afterDistributionResponse.Code, http.StatusOK)
	}
	body := afterDistributionResponse.Body.String()
	if !strings.Contains(body, "Выдача помощи сохранена, остаток регионального штаба обновлен.") {
		t.Fatalf("post-distribution stock missing success state: %s", body)
	}
	if !strings.Contains(body, "Не всем получателям удалось отправить VK-уведомление, но остаток уже сохранен.") {
		t.Fatalf("post-distribution stock missing alert warning: %s", body)
	}
	if !strings.Contains(body, "Низкий остаток") || !strings.Contains(body, ">7<") {
		t.Fatalf("post-distribution stock missing breached low-stock row: %s", body)
	}

	conflictResponse := httptest.NewRecorder()
	conflictRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/distributions/new",
		strings.NewReader(url.Values{
			"category_id": {"10"},
			"quantity":    {"100"},
			"confirm":     {"yes"},
		}.Encode()),
	)
	conflictRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	conflictRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(conflictResponse, conflictRequest)

	if conflictResponse.Code != http.StatusConflict {
		t.Fatalf("distribution conflict status = %d, want %d", conflictResponse.Code, http.StatusConflict)
	}
	if !strings.Contains(conflictResponse.Body.String(), "Запрошенное количество превышает доступный остаток.") {
		t.Fatalf("distribution conflict missing russian validation: %s", conflictResponse.Body.String())
	}
}

func mustNewS4SmokeHandler(t *testing.T, state *s4SmokeState) http.Handler {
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
		CategoryCatalog:       stubCategoryCatalog{},
		RegionalHQs:           stubRegionalHeadquartersCatalog{},
		ShipmentService:       stubShipmentService{},
		ShipmentPhotos:        stubShipmentPhotoService{},
		RegionalShipments:     noopRegionalShipmentService{},
		RegionalStock:         state,
		RegionalDistribution:  state,
		RegionalThresholds:    state,
		RegionalReplenishment: noopRegionalReplenishmentService{},
	})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	return handler
}

func categoryNameByID(categoryID int64) string {
	switch categoryID {
	case 10:
		return "Rice"
	case 11:
		return "Water"
	default:
		return "Unknown"
	}
}

func categoryUnitByID(categoryID int64) string {
	switch categoryID {
	case 10:
		return "kg"
	case 11:
		return "bottle"
	default:
		return "unit"
	}
}

func cloneThresholdPointer(source *int64) *int64 {
	if source == nil {
		return nil
	}

	value := *source
	return &value
}
