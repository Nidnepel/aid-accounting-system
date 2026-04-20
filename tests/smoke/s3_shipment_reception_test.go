package smoke

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type mutableRegionalShipmentService struct {
	pending []logistics.InboundPendingShipment
	details map[int64]logistics.InboundShipmentDetail
}

func newMutableRegionalShipmentService() *mutableRegionalShipmentService {
	now := time.Now()
	return &mutableRegionalShipmentService{
		pending: []logistics.InboundPendingShipment{
			{ID: 801, OriginHeadquartersID: 1, OriginHeadquartersName: "Центральный штаб", Status: logistics.ShipmentStatusPending, TotalLines: 2, CreatedAt: now},
			{ID: 802, OriginHeadquartersID: 1, OriginHeadquartersName: "Центральный штаб", Status: logistics.ShipmentStatusPending, TotalLines: 1, CreatedAt: now.Add(-time.Minute)},
		},
		details: map[int64]logistics.InboundShipmentDetail{
			801: {
				ID:                        801,
				OriginHeadquartersID:      1,
				OriginHeadquartersName:    "Центральный штаб",
				DestinationHeadquartersID: 7,
				Status:                    logistics.ShipmentStatusPending,
				CreatedAt:                 now,
				Lines: []logistics.InboundShipmentLine{
					{ShipmentLineID: 1801, CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 12},
					{ShipmentLineID: 1802, CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottles", ExpectedQuantity: 4},
				},
			},
			802: {
				ID:                        802,
				OriginHeadquartersID:      1,
				OriginHeadquartersName:    "Центральный штаб",
				DestinationHeadquartersID: 7,
				Status:                    logistics.ShipmentStatusPending,
				CreatedAt:                 now.Add(-time.Minute),
				Lines: []logistics.InboundShipmentLine{
					{ShipmentLineID: 2801, CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 10},
				},
			},
		},
	}
}

func (s *mutableRegionalShipmentService) PendingInboundShipments(_ context.Context, headquartersID int64) ([]logistics.InboundPendingShipment, error) {
	return append([]logistics.InboundPendingShipment(nil), s.pending...), nil
}

func (s *mutableRegionalShipmentService) InboundShipmentDetail(_ context.Context, shipmentID, destinationHeadquartersID int64) (logistics.InboundShipmentDetail, error) {
	detail, ok := s.details[shipmentID]
	if !ok || detail.DestinationHeadquartersID != destinationHeadquartersID {
		return logistics.InboundShipmentDetail{}, sql.ErrNoRows
	}
	return detail, nil
}

func (s *mutableRegionalShipmentService) ReceiveShipment(_ context.Context, command logistics.ReceiveShipmentCommand) (logistics.ReceiveShipmentResult, error) {
	detail, ok := s.details[command.ShipmentID]
	if !ok || detail.DestinationHeadquartersID != command.DestinationHeadquartersID {
		return logistics.ReceiveShipmentResult{}, sql.ErrNoRows
	}
	if detail.Status == logistics.ShipmentStatusReceived {
		return logistics.ReceiveShipmentResult{}, logistics.ErrShipmentAlreadyReceived
	}

	actualByLine := make(map[int64]int64, len(command.Lines))
	for _, line := range command.Lines {
		actualByLine[line.ShipmentLineID] = line.ActualQuantity
	}

	hasDiscrepancy := false
	for idx := range detail.Lines {
		actual := actualByLine[detail.Lines[idx].ShipmentLineID]
		detail.Lines[idx].ActualQuantity = &actual
		if actual < detail.Lines[idx].ExpectedQuantity {
			hasDiscrepancy = true
		}
	}
	detail.Status = logistics.ShipmentStatusReceived
	detail.HasDiscrepancy = hasDiscrepancy
	s.details[command.ShipmentID] = detail

	filtered := s.pending[:0]
	for _, pending := range s.pending {
		if pending.ID != command.ShipmentID {
			filtered = append(filtered, pending)
		}
	}
	s.pending = filtered

	return logistics.ReceiveShipmentResult{
		ShipmentID:     command.ShipmentID,
		ReceptionID:    command.ShipmentID + 1000,
		HasDiscrepancy: hasDiscrepancy,
	}, nil
}

func TestS3ShipmentReceptionSmoke(t *testing.T) {
	regionalShipments := newMutableRegionalShipmentService()
	handler := mustNewS3SmokeHandler(t, regionalShipments)
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/regional/shipments", nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listResponse.Body.String(), "Поставка №801") || !strings.Contains(listResponse.Body.String(), "Поставка №802") {
		t.Fatalf("list page missing pending shipments: %s", listResponse.Body.String())
	}

	confirmExactResponse := httptest.NewRecorder()
	confirmExactRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/801/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"1801", "1802"},
			"actual_quantity":  {"12", "4"},
		}.Encode()),
	)
	confirmExactRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmExactRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmExactResponse, confirmExactRequest)

	if confirmExactResponse.Code != http.StatusOK {
		t.Fatalf("exact confirmation status = %d, want %d", confirmExactResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmExactResponse.Body.String(), "Подтверждение приемки поставки №801") {
		t.Fatalf("exact confirmation body missing heading: %s", confirmExactResponse.Body.String())
	}

	finalizeExactResponse := httptest.NewRecorder()
	finalizeExactRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/801/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"1801", "1802"},
			"actual_quantity":  {"12", "4"},
			"confirm":          {"yes"},
		}.Encode()),
	)
	finalizeExactRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeExactRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeExactResponse, finalizeExactRequest)

	if finalizeExactResponse.Code != http.StatusSeeOther {
		t.Fatalf("exact finalize status = %d, want %d", finalizeExactResponse.Code, http.StatusSeeOther)
	}

	exactResultResponse := httptest.NewRecorder()
	exactResultRequest := httptest.NewRequest(http.MethodGet, finalizeExactResponse.Header().Get("Location"), nil)
	exactResultRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(exactResultResponse, exactResultRequest)

	if exactResultResponse.Code != http.StatusOK {
		t.Fatalf("exact result status = %d, want %d", exactResultResponse.Code, http.StatusOK)
	}
	if !strings.Contains(exactResultResponse.Body.String(), "Приемка зафиксирована без расхождений. Региональный остаток обновлен.") {
		t.Fatalf("exact result missing success message: %s", exactResultResponse.Body.String())
	}

	finalizeDiscrepancyResponse := httptest.NewRecorder()
	finalizeDiscrepancyRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/802/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"2801"},
			"actual_quantity":  {"7"},
			"confirm":          {"yes"},
		}.Encode()),
	)
	finalizeDiscrepancyRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	finalizeDiscrepancyRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeDiscrepancyResponse, finalizeDiscrepancyRequest)

	if finalizeDiscrepancyResponse.Code != http.StatusSeeOther {
		t.Fatalf("discrepancy finalize status = %d, want %d", finalizeDiscrepancyResponse.Code, http.StatusSeeOther)
	}

	discrepancyResultResponse := httptest.NewRecorder()
	discrepancyResultRequest := httptest.NewRequest(http.MethodGet, finalizeDiscrepancyResponse.Header().Get("Location"), nil)
	discrepancyResultRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(discrepancyResultResponse, discrepancyResultRequest)

	if discrepancyResultResponse.Code != http.StatusOK {
		t.Fatalf("discrepancy result status = %d, want %d", discrepancyResultResponse.Code, http.StatusOK)
	}
	if !strings.Contains(discrepancyResultResponse.Body.String(), "Приемка зафиксирована с расхождением.") {
		t.Fatalf("discrepancy result missing warning: %s", discrepancyResultResponse.Body.String())
	}

	repeatResponse := httptest.NewRecorder()
	repeatRequest := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/802/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"2801"},
			"actual_quantity":  {"7"},
			"confirm":          {"yes"},
		}.Encode()),
	)
	repeatRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	repeatRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(repeatResponse, repeatRequest)

	if repeatResponse.Code != http.StatusConflict {
		t.Fatalf("repeat finalize status = %d, want %d", repeatResponse.Code, http.StatusConflict)
	}
}

func mustNewS3SmokeHandler(t *testing.T, regionalShipments *mutableRegionalShipmentService) http.Handler {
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
		RegionalShipments:     regionalShipments,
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
