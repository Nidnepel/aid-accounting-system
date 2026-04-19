package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type stubRegionalShipmentService struct {
	pending []logistics.InboundPendingShipment
	detail  logistics.InboundShipmentDetail
	receive logistics.ReceiveShipmentResult
	err     error
}

func (s stubRegionalShipmentService) PendingInboundShipments(_ context.Context, headquartersID int64) ([]logistics.InboundPendingShipment, error) {
	return append([]logistics.InboundPendingShipment(nil), s.pending...), nil
}

func (s stubRegionalShipmentService) InboundShipmentDetail(_ context.Context, shipmentID, destinationHeadquartersID int64) (logistics.InboundShipmentDetail, error) {
	return s.detail, s.err
}

func (s stubRegionalShipmentService) ReceiveShipment(_ context.Context, command logistics.ReceiveShipmentCommand) (logistics.ReceiveShipmentResult, error) {
	return s.receive, s.err
}

func TestRegionalShipmentsShowsEmptyStateForAssignedHeadquarters(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalDeps(t, stubRegionalShipmentService{})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/shipments", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, ">Входящие поставки<") {
		t.Fatalf("regional shipments page missing heading: %s", body)
	}
	if !strings.Contains(body, "Сейчас нет поставок, ожидающих приемки.") {
		t.Fatalf("regional shipments page missing empty state: %s", body)
	}
}

func TestRegionalReceivePageShowsExpectedAndActualTablesWithoutPhotoLinks(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalDeps(t, stubRegionalShipmentService{
		detail: logistics.InboundShipmentDetail{
			ID:                        501,
			OriginHeadquartersID:      1,
			OriginHeadquartersName:    "Центральный штаб",
			DestinationHeadquartersID: 7,
			Status:                    logistics.ShipmentStatusPending,
			CreatedAt:                 time.Now(),
			Lines: []logistics.InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25},
			},
		},
	})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/regional/shipments/501/receive", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "<th>Ожидалось</th>") || !strings.Contains(body, "<th>Фактически принято</th>") {
		t.Fatalf("regional receive page missing expected/actual columns: %s", body)
	}
	if strings.Contains(body, "/photos/") {
		t.Fatalf("regional receive page unexpectedly exposes shipment photos: %s", body)
	}
}

func TestRegionalReceiveConfirmExplainsStockIncreaseAndDiscrepancyOutcome(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalDeps(t, stubRegionalShipmentService{
		detail: logistics.InboundShipmentDetail{
			ID:                        501,
			OriginHeadquartersID:      1,
			OriginHeadquartersName:    "Центральный штаб",
			DestinationHeadquartersID: 7,
			Status:                    logistics.ShipmentStatusPending,
			CreatedAt:                 time.Now(),
			Lines: []logistics.InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25},
			},
		},
	})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/501/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"1001"},
			"actual_quantity":  {"20"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "остаток регионального штаба увеличится по введенным фактическим количествам") {
		t.Fatalf("regional confirmation missing stock impact explanation: %s", body)
	}
	if !strings.Contains(body, "меньшие значения будут зафиксированы как расхождение") {
		t.Fatalf("regional confirmation missing discrepancy explanation: %s", body)
	}
}

func TestRegionalReceiveRejectsOverReceiptWithRussianValidation(t *testing.T) {
	handler := mustNewTestHandlerWithRegionalDeps(t, stubRegionalShipmentService{
		detail: logistics.InboundShipmentDetail{
			ID:                        501,
			OriginHeadquartersID:      1,
			OriginHeadquartersName:    "Центральный штаб",
			DestinationHeadquartersID: 7,
			Status:                    logistics.ShipmentStatusPending,
			CreatedAt:                 time.Now(),
			Lines: []logistics.InboundShipmentLine{
				{ShipmentLineID: 1001, CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25},
			},
		},
	})
	sessionCookie := loginAndReturnCookie(t, handler, "regional-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/regional/shipments/501/receive",
		strings.NewReader(url.Values{
			"shipment_line_id": {"1001"},
			"actual_quantity":  {"26"},
			"confirm":          {"yes"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Фактически принятое количество не может превышать отправленное.") {
		t.Fatalf("regional receive validation missing russian message: %s", response.Body.String())
	}
}
