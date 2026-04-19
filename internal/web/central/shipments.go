package central

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type ShipmentListPageData struct {
	Title                string
	Heading              string
	Intro                string
	Shipments            []logistics.PendingShipment
	HasShipments         bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type ShipmentFormData struct {
	Title                     string
	Heading                   string
	Intro                     string
	Error                     string
	DestinationHeadquartersID int64
	Destinations              []reference.Headquarters
	Categories                []reference.Category
	Lines                     []ShipmentFormLine
	WorkspaceHomeLabel        string
	WorkspaceHomeHref         string
	WorkspaceHomeCurrent      bool
	LogoutVisible             bool
}

type ShipmentFormLine struct {
	CategoryID int64
	Quantity   int64
}

type ShipmentConfirmData struct {
	Title                     string
	Heading                   string
	DestinationHeadquartersID int64
	DestinationHeadquarters   string
	Lines                     []ShipmentConfirmLine
	WorkspaceHomeLabel        string
	WorkspaceHomeHref         string
	WorkspaceHomeCurrent      bool
	LogoutVisible             bool
}

type ShipmentConfirmLine struct {
	CategoryID    int64
	Category      string
	UnitOfMeasure string
	Quantity      int64
}

type ShipmentDetailPageData struct {
	Title                string
	Heading              string
	Success              string
	Warning              string
	Shipment             logistics.ShipmentDetail
	Photos               []media.ShipmentPhoto
	HasPhotos            bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

func (h *Handlers) shipmentListPage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	shipments, err := h.shipments.PendingShipments(r.Context(), user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load shipments", http.StatusInternalServerError)
		return
	}

	data := ShipmentListPageData{
		Title:              "Поставки",
		Heading:            "Поставки",
		Intro:              "Здесь отображаются поставки центрального штаба.",
		Shipments:          shipments,
		HasShipments:       len(shipments) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_shipments", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) shipmentForm(w http.ResponseWriter, r *http.Request) {
	h.renderShipmentForm(w, r, h.newShipmentFormData())
}

func (h *Handlers) shipmentSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := parseRequestForm(r); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	if r.FormValue("add_line") == "yes" {
		formData, _, _, err := h.parseDraftShipmentForm(r)
		if err != nil {
			http.Error(w, "failed to load shipment form options", http.StatusInternalServerError)
			return
		}
		formData.Lines = append(formData.Lines, ShipmentFormLine{})
		h.renderShipmentForm(w, r, formData)
		return
	}

	formData, command, confirmData, err := h.parseShipmentForm(r, user.HeadquartersID, user.ID)
	if err != nil {
		formData.Error = err.Error()
		h.renderShipmentFormWithStatus(w, r, http.StatusBadRequest, formData)
		return
	}

	if r.FormValue("confirm") != "yes" {
		if err := h.renderer.Render(w, http.StatusOK, "central_shipment_confirm", confirmData); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	result, err := h.shipments.CreateShipment(r.Context(), command)
	if err != nil {
		formData.Error = shipmentErrorMessage(err)
		statusCode := http.StatusInternalServerError
		if errors.Is(err, logistics.ErrInvalidShipment) || errors.Is(err, logistics.ErrInvalidShipmentScope) {
			statusCode = http.StatusBadRequest
		}
		if errors.Is(err, logistics.ErrInsufficientStock) {
			statusCode = http.StatusConflict
		}
		h.renderShipmentFormWithStatus(w, r, statusCode, formData)
		return
	}

	photoWarning := false
	if r.MultipartForm != nil {
		for _, header := range r.MultipartForm.File["photos"] {
			if header.Filename == "" {
				continue
			}

			file, err := header.Open()
			if err != nil {
				photoWarning = true
				continue
			}

			_, saveErr := h.shipmentPhotos.SaveShipmentPhoto(r.Context(), result.ShipmentID, header.Filename, header.Header.Get("Content-Type"), file)
			_ = file.Close()
			if saveErr != nil {
				photoWarning = true
			}
		}
	}

	redirectURL := "/central/shipments/" + strconv.FormatInt(result.ShipmentID, 10) + "?created=yes"
	if photoWarning {
		redirectURL += "&photos=warning"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handlers) shipmentDetailPage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	shipmentID, err := strconv.ParseInt(r.PathValue("shipmentID"), 10, 64)
	if err != nil || shipmentID <= 0 {
		http.NotFound(w, r)
		return
	}

	detail, err := h.shipments.ShipmentDetail(r.Context(), shipmentID, user.HeadquartersID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "failed to load shipment", http.StatusInternalServerError)
		return
	}

	photos, err := h.shipmentPhotos.ListShipmentPhotos(r.Context(), shipmentID)
	if err != nil {
		http.Error(w, "failed to load shipment photos", http.StatusInternalServerError)
		return
	}

	data := ShipmentDetailPageData{
		Title:              "Поставка #" + strconv.FormatInt(detail.ID, 10),
		Heading:            "Поставка #" + strconv.FormatInt(detail.ID, 10),
		Shipment:           detail,
		Photos:             photos,
		HasPhotos:          len(photos) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
	if r.URL.Query().Get("created") == "yes" {
		data.Success = "Отправка сохранена и ожидает приемки."
	}
	if r.URL.Query().Get("photos") == "warning" {
		data.Warning = "Отправка сохранена, но часть фотографий не удалось прикрепить. Попробуйте добавить их позже."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_shipment_detail", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) parseShipmentForm(r *http.Request, originHeadquartersID, actorUserID int64) (ShipmentFormData, logistics.CreateShipmentCommand, ShipmentConfirmData, error) {
	data, categories, destinations, err := h.parseDraftShipmentForm(r)
	if err != nil {
		return h.newShipmentFormData(), logistics.CreateShipmentCommand{}, ShipmentConfirmData{}, errors.New("не удалось загрузить справочники для отправки")
	}

	categoryIndex := make(map[int64]reference.Category, len(categories))
	for _, category := range categories {
		categoryIndex[category.ID] = category
	}
	destinationIndex := make(map[int64]reference.Headquarters, len(destinations))
	for _, headquarters := range destinations {
		destinationIndex[headquarters.ID] = headquarters
	}

	destination, ok := destinationIndex[data.DestinationHeadquartersID]
	if !ok || data.DestinationHeadquartersID <= 0 {
		return data, logistics.CreateShipmentCommand{}, ShipmentConfirmData{}, errors.New("Выберите региональный штаб для отправки.")
	}

	commandLines := make([]logistics.CreateShipmentLine, 0, len(data.Lines))
	confirmLines := make([]ShipmentConfirmLine, 0, len(data.Lines))
	hasAnyLine := false

	for _, line := range data.Lines {
		hasCategory := line.CategoryID > 0
		hasQuantity := line.Quantity > 0
		if !hasCategory && !hasQuantity {
			continue
		}
		hasAnyLine = true

		if !hasCategory || !hasQuantity {
			return data, logistics.CreateShipmentCommand{}, ShipmentConfirmData{}, errors.New("Заполните категорию и количество в каждой непустой строке отправки.")
		}

		category, exists := categoryIndex[line.CategoryID]
		if !exists {
			return data, logistics.CreateShipmentCommand{}, ShipmentConfirmData{}, errors.New("Выберите доступную категорию для каждой строки отправки.")
		}

		commandLines = append(commandLines, logistics.CreateShipmentLine{
			CategoryID: line.CategoryID,
			Quantity:   line.Quantity,
		})
		confirmLines = append(confirmLines, ShipmentConfirmLine{
			CategoryID:    category.ID,
			Category:      category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
			Quantity:      line.Quantity,
		})
	}

	if !hasAnyLine {
		return data, logistics.CreateShipmentCommand{}, ShipmentConfirmData{}, errors.New("Добавьте хотя бы одну строку отправки.")
	}

	command := logistics.CreateShipmentCommand{
		ActorUserID:               actorUserID,
		OriginHeadquartersID:      originHeadquartersID,
		DestinationHeadquartersID: data.DestinationHeadquartersID,
		Lines:                     commandLines,
	}

	return data, command, ShipmentConfirmData{
		Title:                     "Подтверждение отправки",
		Heading:                   "Подтверждение отправки",
		DestinationHeadquartersID: destination.ID,
		DestinationHeadquarters:   destination.Name,
		Lines:                     confirmLines,
		WorkspaceHomeLabel:        "Вернуться на главную",
		WorkspaceHomeHref:         "/central/",
		LogoutVisible:             true,
	}, nil
}

func (h *Handlers) parseDraftShipmentForm(r *http.Request) (ShipmentFormData, []reference.Category, []reference.Headquarters, error) {
	data := h.newShipmentFormData()

	categories, err := h.categoryCatalog.ListCategories(r.Context())
	if err != nil {
		return data, nil, nil, err
	}
	destinations, err := h.regionalHQs.ListRegionalHeadquarters(r.Context())
	if err != nil {
		return data, nil, nil, err
	}

	data.Categories = categories
	data.Destinations = destinations

	if destinationID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("destination_headquarters_id")), 10, 64); err == nil && destinationID > 0 {
		data.DestinationHeadquartersID = destinationID
	}

	categoryValues := r.Form["category_id"]
	quantityValues := r.Form["quantity"]
	lineCount := len(categoryValues)
	if len(quantityValues) > lineCount {
		lineCount = len(quantityValues)
	}
	if lineCount == 0 {
		return data, categories, destinations, nil
	}

	data.Lines = make([]ShipmentFormLine, 0, lineCount)
	for idx := 0; idx < lineCount; idx++ {
		line := ShipmentFormLine{}
		if idx < len(categoryValues) {
			if categoryID, err := strconv.ParseInt(strings.TrimSpace(categoryValues[idx]), 10, 64); err == nil && categoryID > 0 {
				line.CategoryID = categoryID
			}
		}
		if idx < len(quantityValues) {
			if quantity, err := strconv.ParseInt(strings.TrimSpace(quantityValues[idx]), 10, 64); err == nil && quantity > 0 {
				line.Quantity = quantity
			}
		}
		data.Lines = append(data.Lines, line)
	}

	return data, categories, destinations, nil
}

func (h *Handlers) newShipmentFormData() ShipmentFormData {
	return ShipmentFormData{
		Title:              "Создание отправки",
		Heading:            "Создание отправки",
		Intro:              "Выберите региональный штаб и добавьте одну или несколько строк. Остатки центрального штаба уменьшатся после подтверждения.",
		Lines:              []ShipmentFormLine{{}},
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}

func (h *Handlers) renderShipmentForm(w http.ResponseWriter, r *http.Request, data ShipmentFormData) {
	h.renderShipmentFormWithStatus(w, r, http.StatusOK, data)
}

func (h *Handlers) renderShipmentFormWithStatus(w http.ResponseWriter, r *http.Request, statusCode int, data ShipmentFormData) {
	categories, err := h.categoryCatalog.ListCategories(r.Context())
	if err != nil {
		http.Error(w, "failed to load categories", http.StatusInternalServerError)
		return
	}
	destinations, err := h.regionalHQs.ListRegionalHeadquarters(r.Context())
	if err != nil {
		http.Error(w, "failed to load regional headquarters", http.StatusInternalServerError)
		return
	}
	data.Categories = categories
	data.Destinations = destinations
	if len(data.Lines) == 0 {
		data.Lines = []ShipmentFormLine{{}}
	}

	if err := h.renderer.Render(w, statusCode, "central_shipment_form", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func parseRequestForm(r *http.Request) error {
	contentType := r.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return r.ParseMultipartForm(32 << 20)
	}

	return r.ParseForm()
}

func shipmentErrorMessage(err error) string {
	switch {
	case errors.Is(err, logistics.ErrInvalidShipment), errors.Is(err, logistics.ErrInvalidShipmentScope):
		return "Проверьте состав отправки и выбранный региональный штаб."
	case errors.Is(err, logistics.ErrInsufficientStock):
		return "Недостаточно остатков центрального штаба для выбранных количеств."
	default:
		return "Не удалось сохранить отправку."
	}
}
