package web

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
)

func TestCentralShipmentsShowsEmptyStateAndPrimaryAction(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{}, stubShipmentPhotoService{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/shipments", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "<th>Номер</th>") || !strings.Contains(body, "<th>Региональный штаб</th>") || !strings.Contains(body, "<th>Позиций в составе</th>") || !strings.Contains(body, "<th>Статус</th>") {
		t.Fatalf("shipments page missing table headers: %s", body)
	}
	if !strings.Contains(body, "Пока в системе еще нет поставок.") {
		t.Fatalf("shipments page missing empty state: %s", body)
	}
	if !strings.Contains(body, "Создать отправку") {
		t.Fatalf("shipments page missing primary action: %s", body)
	}
	if !strings.Contains(body, ">Поставки<") {
		t.Fatalf("shipments page missing normalized page heading: %s", body)
	}
	if !strings.Contains(body, "Здесь отображаются поставки центрального штаба.") {
		t.Fatalf("shipments page missing corrected table intro: %s", body)
	}
	if strings.Index(body, "Создать отправку") > strings.Index(body, "Здесь отображаются поставки центрального штаба.") {
		t.Fatalf("shipments page intro should be placed after the create button block and above the table: %s", body)
	}
}

func TestCentralShipmentFormShowsCompositionTable(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{}, stubShipmentPhotoService{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/shipments/new", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "<th>№ строки</th>") || !strings.Contains(body, "<th>Категория</th>") || !strings.Contains(body, "<th>Количество</th>") {
		t.Fatalf("shipment form missing composition table headers: %s", body)
	}
	if strings.Contains(body, "<fieldset") {
		t.Fatalf("shipment form still renders composition as fieldsets instead of a table: %s", body)
	}
	if !strings.Contains(body, "Перейти к подтверждению") || !strings.Contains(body, "Добавить строку") {
		t.Fatalf("shipment form missing primary actions: %s", body)
	}
}

func TestCentralShipmentConfirmShowsDestinationAndSummary(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{}, stubShipmentPhotoService{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/central/shipments/new",
		strings.NewReader(url.Values{
			"destination_headquarters_id": {"7"},
			"category_id":                 {"10", "11"},
			"quantity":                    {"25", "8"},
		}.Encode()),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Региональный штаб 1") {
		t.Fatalf("confirm page missing destination: %s", body)
	}
	if !strings.Contains(body, "Подтвердить отправку") {
		t.Fatalf("confirm page missing primary action: %s", body)
	}
	if !strings.Contains(body, "Фотографии отправки") {
		t.Fatalf("confirm page missing photo field: %s", body)
	}
	if !strings.Contains(body, "<th>№ строки</th>") || !strings.Contains(body, "<th>Категория</th>") || !strings.Contains(body, "<th>Количество</th>") || !strings.Contains(body, "<th>Единица измерения</th>") {
		t.Fatalf("shipment confirm page missing composition table headers: %s", body)
	}
	if strings.Contains(body, "<dt>Категория</dt>") || strings.Contains(body, "<dt>Количество</dt>") {
		t.Fatalf("shipment confirm page still renders shipment lines as definition lists instead of a table: %s", body)
	}
}

func TestCentralShipmentRejectsInsufficientStock(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{
		createErr: logistics.ErrInsufficientStock,
	}, stubShipmentPhotoService{})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	mustWriteShipmentConfirmField(t, writer, "destination_headquarters_id", "7")
	mustWriteShipmentConfirmField(t, writer, "category_id", "10")
	mustWriteShipmentConfirmField(t, writer, "quantity", "25")
	mustWriteShipmentConfirmField(t, writer, "confirm", "yes")
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close(): %v", err)
	}

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/central/shipments/new", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(response.Body.String(), "Недостаточно остатков центрального штаба") {
		t.Fatalf("insufficient-stock validation missing: %s", response.Body.String())
	}
}

func TestCentralShipmentDetailShowsSuccessAndPhotoLink(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{
		detail: logistics.ShipmentDetail{
			ID:                          501,
			OriginHeadquartersID:        1,
			DestinationHeadquartersID:   7,
			DestinationHeadquartersName: "Региональный штаб 1",
			Status:                      logistics.ShipmentStatusPending,
			CreatedAt:                   time.Now(),
			Lines: []logistics.ShipmentDetailLine{
				{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 25},
				{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottles", Quantity: 8},
			},
		},
	}, stubShipmentPhotoService{
		photos: []media.ShipmentPhoto{
			{ID: 901, ShipmentID: 501, OriginalFilename: "shipment-1.jpg"},
		},
	})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/central/shipments/501?created=yes", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(body, "Отправка сохранена и ожидает приемки.") {
		t.Fatalf("detail page missing success state: %s", body)
	}
	if !strings.Contains(body, "Поставка #501") {
		t.Fatalf("detail page missing normalized shipment heading: %s", body)
	}
	if !strings.Contains(body, "<th>№ строки</th>") || !strings.Contains(body, "<th>Категория</th>") || !strings.Contains(body, "<th>Количество</th>") || !strings.Contains(body, "<th>Единица измерения</th>") {
		t.Fatalf("detail page missing composition table headers: %s", body)
	}
	if !strings.Contains(body, "<td>1</td>") || !strings.Contains(body, "<td>2</td>") {
		t.Fatalf("detail page missing line numbers: %s", body)
	}
	if !strings.Contains(body, `/photos/901`) {
		t.Fatalf("detail page missing photo link: %s", body)
	}
}

func TestShipmentPhotoRequiresAuthorizedCentralScope(t *testing.T) {
	handler := mustNewTestHandlerWithDeps(t, stubShipmentService{}, stubShipmentPhotoService{
		openPhoto: media.ShipmentPhoto{
			ID:               901,
			ShipmentID:       501,
			OriginalFilename: "shipment-1.jpg",
			ContentType:      "image/jpeg",
		},
		openBody: "binary-photo",
	})
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/photos/901", nil)
	request.AddCookie(sessionCookie)

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("ServeHTTP() status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("Content-Type = %q, want %q", got, "image/jpeg")
	}
	body, _ := io.ReadAll(response.Result().Body)
	if string(body) != "binary-photo" {
		t.Fatalf("photo body = %q, want %q", string(body), "binary-photo")
	}
}

func mustWriteShipmentConfirmField(t *testing.T, writer *multipart.Writer, field, value string) {
	t.Helper()

	if err := writer.WriteField(field, value); err != nil {
		t.Fatalf("WriteField(%q): %v", field, err)
	}
}
