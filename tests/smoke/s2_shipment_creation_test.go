package smoke

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime/multipart"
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
	"github.com/Nidnepel/aid-accounting-system/internal/media"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
	"github.com/Nidnepel/aid-accounting-system/internal/web"
)

type mutableShipmentService struct {
	stock       *mutableCentralStockService
	nextID      int64
	pending     []logistics.PendingShipment
	detailsByID map[int64]logistics.ShipmentDetail
}

func (s *mutableShipmentService) CreateShipment(_ context.Context, command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error) {
	if len(command.Lines) == 0 {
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
		s.nextID = 701
	}

	detail := logistics.ShipmentDetail{
		ID:                          s.nextID,
		OriginHeadquartersID:        command.OriginHeadquartersID,
		DestinationHeadquartersID:   command.DestinationHeadquartersID,
		DestinationHeadquartersName: "Региональный штаб 1",
		Status:                      logistics.ShipmentStatusPending,
		CreatedAt:                   time.Now(),
		Lines:                       make([]logistics.ShipmentDetailLine, 0, len(command.Lines)),
	}
	for _, line := range command.Lines {
		name := "Rice"
		unit := "kg"
		if line.CategoryID == 11 {
			name = "Water"
			unit = "bottles"
		}
		detail.Lines = append(detail.Lines, logistics.ShipmentDetailLine{
			CategoryID:    line.CategoryID,
			CategoryName:  name,
			UnitOfMeasure: unit,
			Quantity:      line.Quantity,
		})
	}

	s.pending = append(s.pending, logistics.PendingShipment{
		ID:                          s.nextID,
		DestinationHeadquartersID:   command.DestinationHeadquartersID,
		DestinationHeadquartersName: "Региональный штаб 1",
		Status:                      logistics.ShipmentStatusPending,
		TotalLines:                  len(command.Lines),
		CreatedAt:                   detail.CreatedAt,
	})
	if s.detailsByID == nil {
		s.detailsByID = make(map[int64]logistics.ShipmentDetail)
	}
	s.detailsByID[s.nextID] = detail

	result := logistics.CreateShipmentResult{ShipmentID: s.nextID}
	s.nextID++
	return result, nil
}

func (s *mutableShipmentService) PendingShipments(_ context.Context, originHeadquartersID int64) ([]logistics.PendingShipment, error) {
	return append([]logistics.PendingShipment(nil), s.pending...), nil
}

func (s *mutableShipmentService) ShipmentDetail(_ context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error) {
	if detail, ok := s.detailsByID[shipmentID]; ok {
		return detail, nil
	}

	return logistics.ShipmentDetail{}, nil
}

type memoryShipmentPhotoService struct {
	nextID      int64
	photosByID  map[int64]media.ShipmentPhoto
	bodyByID    map[int64]string
	photosByDoc map[int64][]media.ShipmentPhoto
}

func (s *memoryShipmentPhotoService) SaveShipmentPhoto(_ context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (media.ShipmentPhoto, error) {
	if s.nextID == 0 {
		s.nextID = 901
	}
	body, err := io.ReadAll(source)
	if err != nil {
		return media.ShipmentPhoto{}, err
	}
	photo := media.ShipmentPhoto{
		ID:               s.nextID,
		ShipmentID:       shipmentID,
		OriginalFilename: originalFilename,
		ContentType:      contentType,
		CreatedAt:        time.Now(),
	}
	if s.photosByID == nil {
		s.photosByID = make(map[int64]media.ShipmentPhoto)
		s.bodyByID = make(map[int64]string)
		s.photosByDoc = make(map[int64][]media.ShipmentPhoto)
	}
	s.photosByID[photo.ID] = photo
	s.bodyByID[photo.ID] = string(body)
	s.photosByDoc[shipmentID] = append(s.photosByDoc[shipmentID], photo)
	s.nextID++

	return photo, nil
}

func (s *memoryShipmentPhotoService) ListShipmentPhotos(_ context.Context, shipmentID int64) ([]media.ShipmentPhoto, error) {
	return append([]media.ShipmentPhoto(nil), s.photosByDoc[shipmentID]...), nil
}

func (s *memoryShipmentPhotoService) OpenShipmentPhoto(_ context.Context, photoID int64) (media.ShipmentPhoto, io.ReadCloser, error) {
	photo := s.photosByID[photoID]
	return photo, io.NopCloser(strings.NewReader(s.bodyByID[photoID])), nil
}

type smokeRegionalHeadquartersCatalog struct{}

func (smokeRegionalHeadquartersCatalog) ListRegionalHeadquarters(_ context.Context) ([]reference.Headquarters, error) {
	return []reference.Headquarters{
		{ID: 7, Name: "Региональный штаб 1", Code: "regional-hq-1", Kind: "regional"},
	}, nil
}

func TestS2ShipmentCreationSmoke(t *testing.T) {
	stock := &mutableCentralStockService{
		rows: []inventory.CentralStockRow{
			{CategoryID: 10, CategoryName: "Rice", UnitOfMeasure: "kg", Quantity: 40},
			{CategoryID: 11, CategoryName: "Water", UnitOfMeasure: "bottles", Quantity: 20},
		},
	}
	shipments := &mutableShipmentService{stock: stock}
	photos := &memoryShipmentPhotoService{}
	handler := mustNewS2SmokeHandler(t, stock, shipments, photos)
	sessionCookie := loginAndReturnCookie(t, handler, "central-admin", "secret123")

	confirmResponse := httptest.NewRecorder()
	confirmRequest := httptest.NewRequest(
		http.MethodPost,
		"/central/shipments/new",
		strings.NewReader(url.Values{
			"destination_headquarters_id": {"7"},
			"category_id":                 {"10", "11"},
			"quantity":                    {"25", "8"},
		}.Encode()),
	)
	confirmRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	confirmRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(confirmResponse, confirmRequest)

	if confirmResponse.Code != http.StatusOK {
		t.Fatalf("confirmation status = %d, want %d", confirmResponse.Code, http.StatusOK)
	}
	if !strings.Contains(confirmResponse.Body.String(), "Подтверждение отправки") {
		t.Fatalf("confirmation body missing heading: %s", confirmResponse.Body.String())
	}
	if !strings.Contains(confirmResponse.Body.String(), "Фотографии отправки") {
		t.Fatalf("confirmation body missing photo field: %s", confirmResponse.Body.String())
	}

	var multipartBody bytes.Buffer
	writer := multipart.NewWriter(&multipartBody)
	mustWriteMultipartField(t, writer, "destination_headquarters_id", "7")
	mustWriteMultipartField(t, writer, "category_id", "10")
	mustWriteMultipartField(t, writer, "category_id", "11")
	mustWriteMultipartField(t, writer, "quantity", "25")
	mustWriteMultipartField(t, writer, "quantity", "8")
	mustWriteMultipartField(t, writer, "confirm", "yes")
	fileWriter, err := writer.CreateFormFile("photos", "shipment-proof.jpg")
	if err != nil {
		t.Fatalf("CreateFormFile(): %v", err)
	}
	if _, err := fileWriter.Write([]byte("binary-photo")); err != nil {
		t.Fatalf("photo Write(): %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close(): %v", err)
	}

	finalizeResponse := httptest.NewRecorder()
	finalizeRequest := httptest.NewRequest(http.MethodPost, "/central/shipments/new", &multipartBody)
	finalizeRequest.Header.Set("Content-Type", writer.FormDataContentType())
	finalizeRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(finalizeResponse, finalizeRequest)

	if finalizeResponse.Code != http.StatusSeeOther {
		t.Fatalf("finalize status = %d, want %d", finalizeResponse.Code, http.StatusSeeOther)
	}
	location := finalizeResponse.Header().Get("Location")
	if !strings.HasPrefix(location, "/central/shipments/") || !strings.Contains(location, "created=yes") {
		t.Fatalf("finalize redirect = %q, want shipment detail redirect", location)
	}

	detailResponse := httptest.NewRecorder()
	detailRequest := httptest.NewRequest(http.MethodGet, location, nil)
	detailRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(detailResponse, detailRequest)

	if detailResponse.Code != http.StatusOK {
		t.Fatalf("detail status = %d, want %d", detailResponse.Code, http.StatusOK)
	}
	detailBody := detailResponse.Body.String()
	if !strings.Contains(detailBody, "Отправка сохранена и ожидает приемки.") {
		t.Fatalf("detail page missing success state: %s", detailBody)
	}
	if !strings.Contains(detailBody, "<th>№ строки</th>") || !strings.Contains(detailBody, "<th>Категория</th>") || !strings.Contains(detailBody, "<th>Количество</th>") || !strings.Contains(detailBody, "<th>Единица измерения</th>") {
		t.Fatalf("detail page missing shipment composition table: %s", detailBody)
	}
	if !strings.Contains(detailBody, "shipment-proof.jpg") {
		t.Fatalf("detail page missing saved photo link: %s", detailBody)
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/central/shipments", nil)
	listRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(listResponse, listRequest)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("shipments list status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	if !strings.Contains(listResponse.Body.String(), "<th>Номер</th>") || !strings.Contains(listResponse.Body.String(), "<th>Региональный штаб</th>") || !strings.Contains(listResponse.Body.String(), "<th>Позиций в составе</th>") || !strings.Contains(listResponse.Body.String(), "<th>Статус</th>") {
		t.Fatalf("shipments list missing shipment table: %s", listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), "Поставка №701") {
		t.Fatalf("shipments list missing pending shipment: %s", listResponse.Body.String())
	}

	stockResponse := httptest.NewRecorder()
	stockRequest := httptest.NewRequest(http.MethodGet, "/central/stock", nil)
	stockRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(stockResponse, stockRequest)

	if stockResponse.Code != http.StatusOK {
		t.Fatalf("stock status = %d, want %d", stockResponse.Code, http.StatusOK)
	}
	if !strings.Contains(stockResponse.Body.String(), "15") || !strings.Contains(stockResponse.Body.String(), "12") {
		t.Fatalf("stock page missing deducted quantities: %s", stockResponse.Body.String())
	}

	photoID := int64(901)
	photoResponse := httptest.NewRecorder()
	photoRequest := httptest.NewRequest(http.MethodGet, "/photos/"+strconv.FormatInt(photoID, 10), nil)
	photoRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(photoResponse, photoRequest)

	if photoResponse.Code != http.StatusOK {
		t.Fatalf("photo status = %d, want %d", photoResponse.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(photoResponse.Result().Body)
	if string(body) != "binary-photo" {
		t.Fatalf("photo body = %q, want %q", string(body), "binary-photo")
	}
}

func mustNewS2SmokeHandler(
	t *testing.T,
	stock *mutableCentralStockService,
	shipments *mutableShipmentService,
	photos *memoryShipmentPhotoService,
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
		IntakeService:         &mutableIntakeService{stock: stock},
		CategoryCatalog:       smokeCategoryCatalog{},
		RegionalHQs:           smokeRegionalHeadquartersCatalog{},
		ShipmentService:       shipments,
		ShipmentPhotos:        photos,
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

func mustWriteMultipartField(t *testing.T, writer *multipart.Writer, field, value string) {
	t.Helper()
	if err := writer.WriteField(field, value); err != nil {
		t.Fatalf("WriteField(%q): %v", field, err)
	}
}
