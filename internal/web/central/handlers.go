package central

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type StockService interface {
	CentralStock(ctx context.Context, headquartersID int64) ([]inventory.CentralStockRow, error)
}

type IntakeService interface {
	RegisterIntake(ctx context.Context, command logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error)
}

type CategoryCatalog interface {
	ListCategories(ctx context.Context) ([]reference.Category, error)
}

type RegionalHeadquartersCatalog interface {
	ListRegionalHeadquarters(ctx context.Context) ([]reference.Headquarters, error)
}

type ShipmentService interface {
	CreateShipment(ctx context.Context, command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error)
	PendingShipments(ctx context.Context, originHeadquartersID int64) ([]logistics.PendingShipment, error)
	ShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error)
}

type ShipmentPhotoService interface {
	SaveShipmentPhoto(ctx context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (media.ShipmentPhoto, error)
	ListShipmentPhotos(ctx context.Context, shipmentID int64) ([]media.ShipmentPhoto, error)
	OpenShipmentPhoto(ctx context.Context, photoID int64) (media.ShipmentPhoto, io.ReadCloser, error)
}

type Renderer interface {
	Render(w http.ResponseWriter, statusCode int, name string, data any) error
}

type Handlers struct {
	renderer        Renderer
	sessions        *scs.SessionManager
	stock           StockService
	intakes         IntakeService
	categoryCatalog CategoryCatalog
	regionalHQs     RegionalHeadquartersCatalog
	shipments       ShipmentService
	shipmentPhotos  ShipmentPhotoService
}

type Dependencies struct {
	Renderer        Renderer
	SessionManager  *scs.SessionManager
	StockService    StockService
	IntakeService   IntakeService
	CategoryCatalog CategoryCatalog
	RegionalHQs     RegionalHeadquartersCatalog
	ShipmentService ShipmentService
	ShipmentPhotos  ShipmentPhotoService
}

type StockPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Rows                 []inventory.CentralStockRow
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeFormData struct {
	Title                string
	Heading              string
	Intro                string
	Categories           []reference.Category
	Lines                []IntakeFormLine
	Error                string
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeConfirmData struct {
	Title                string
	Heading              string
	Lines                []IntakeConfirmLine
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type IntakeFormLine struct {
	CategoryID int64
	Quantity   int64
}

type IntakeConfirmLine struct {
	CategoryID    int64
	Category      string
	UnitOfMeasure string
	Quantity      int64
}

func NewHandlers(deps Dependencies) (*Handlers, error) {
	switch {
	case deps.Renderer == nil:
		return nil, errors.New("renderer is required")
	case deps.SessionManager == nil:
		return nil, errors.New("session manager is required")
	case deps.StockService == nil:
		return nil, errors.New("stock service is required")
	case deps.IntakeService == nil:
		return nil, errors.New("intake service is required")
	case deps.CategoryCatalog == nil:
		return nil, errors.New("category catalog is required")
	case deps.RegionalHQs == nil:
		return nil, errors.New("regional headquarters catalog is required")
	case deps.ShipmentService == nil:
		return nil, errors.New("shipment service is required")
	case deps.ShipmentPhotos == nil:
		return nil, errors.New("shipment photo service is required")
	default:
		return &Handlers{
			renderer:        deps.Renderer,
			sessions:        deps.SessionManager,
			stock:           deps.StockService,
			intakes:         deps.IntakeService,
			categoryCatalog: deps.CategoryCatalog,
			regionalHQs:     deps.RegionalHQs,
			shipments:       deps.ShipmentService,
			shipmentPhotos:  deps.ShipmentPhotos,
		}, nil
	}
}

func (h *Handlers) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("GET /central/stock", wrap(http.HandlerFunc(h.stockPage)))
	mux.Handle("GET /central/intake", wrap(http.HandlerFunc(h.intakeForm)))
	mux.Handle("POST /central/intake", wrap(http.HandlerFunc(h.intakeSubmit)))
	mux.Handle("GET /central/shipments", wrap(http.HandlerFunc(h.shipmentListPage)))
	mux.Handle("GET /central/shipments/new", wrap(http.HandlerFunc(h.shipmentForm)))
	mux.Handle("POST /central/shipments/new", wrap(http.HandlerFunc(h.shipmentSubmit)))
	mux.Handle("GET /central/shipments/{shipmentID}", wrap(http.HandlerFunc(h.shipmentDetailPage)))
}

func (h *Handlers) stockPage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	rows, err := h.stock.CentralStock(r.Context(), user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load stock", http.StatusInternalServerError)
		return
	}

	data := StockPageData{
		Title:              "Остатки центрального штаба",
		Heading:            "Остатки центрального штаба",
		Intro:              "Остатки рассчитываются по журналу движений только для центрального штаба.",
		Rows:               rows,
		HasRows:            len(rows) > 0,
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
	if r.URL.Query().Get("intake") == "created" {
		data.Success = "Поступление сохранено, остатки обновлены."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_stock", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) intakeForm(w http.ResponseWriter, r *http.Request) {
	h.renderIntakeForm(w, r, h.newIntakeFormData())
}

func (h *Handlers) intakeSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	if r.FormValue("add_line") == "yes" {
		formData, _, err := h.parseDraftIntakeForm(r)
		if err != nil {
			http.Error(w, "failed to load categories", http.StatusInternalServerError)
			return
		}
		formData.Lines = append(formData.Lines, IntakeFormLine{})
		h.renderIntakeForm(w, r, formData)
		return
	}

	formData, commandLines, confirmLines, err := h.parseIntakeForm(r)
	if err != nil {
		formData.Error = err.Error()
		h.renderIntakeFormWithStatus(w, r, http.StatusBadRequest, formData)
		return
	}

	if r.FormValue("confirm") != "yes" {
		if err := h.renderer.Render(w, http.StatusOK, "central_intake_confirm", IntakeConfirmData{
			Title:              "Подтверждение поступления",
			Heading:            "Подтверждение поступления",
			Lines:              confirmLines,
			WorkspaceHomeLabel: "Вернуться на главную",
			WorkspaceHomeHref:  "/central/",
			LogoutVisible:      true,
		}); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	_, err = h.intakes.RegisterIntake(r.Context(), logistics.RegisterIntakeCommand{
		ActorUserID:           user.ID,
		CentralHeadquartersID: user.HeadquartersID,
		Lines:                 commandLines,
	})
	if err != nil {
		formData.Error = "Не удалось сохранить поступление."
		h.renderIntakeFormWithStatus(w, r, http.StatusInternalServerError, formData)
		return
	}

	http.Redirect(w, r, "/central/stock?intake=created", http.StatusSeeOther)
}

func (h *Handlers) parseIntakeForm(r *http.Request) (IntakeFormData, []logistics.RegisterIntakeLine, []IntakeConfirmLine, error) {
	data, categories, err := h.parseDraftIntakeForm(r)
	if err != nil {
		return h.newIntakeFormData(), nil, nil, errors.New("failed to load categories")
	}

	categoryIndex := make(map[int64]reference.Category, len(categories))
	for _, category := range categories {
		categoryIndex[category.ID] = category
	}

	commandLines := make([]logistics.RegisterIntakeLine, 0, len(data.Lines))
	confirmLines := make([]IntakeConfirmLine, 0, len(data.Lines))
	hasAnyLine := false

	for _, line := range data.Lines {
		hasCategory := line.CategoryID > 0
		hasQuantity := line.Quantity > 0

		if !hasCategory && !hasQuantity {
			continue
		}
		hasAnyLine = true

		if !hasCategory || !hasQuantity {
			return data, nil, nil, errors.New("Заполните категорию и количество в каждой непустой строке.")
		}

		category, ok := categoryIndex[line.CategoryID]
		if !ok {
			return data, nil, nil, errors.New("Выберите доступную категорию для каждой строки поступления.")
		}

		if line.Quantity <= 0 {
			return data, nil, nil, errors.New("Количество в каждой строке должно быть больше нуля.")
		}

		commandLines = append(commandLines, logistics.RegisterIntakeLine{
			CategoryID: line.CategoryID,
			Quantity:   line.Quantity,
		})
		confirmLines = append(confirmLines, IntakeConfirmLine{
			CategoryID:    category.ID,
			Category:      category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
			Quantity:      line.Quantity,
		})
	}

	if !hasAnyLine {
		return data, nil, nil, errors.New("Добавьте хотя бы одну строку поступления.")
	}

	return data, commandLines, confirmLines, nil
}

func (h *Handlers) parseDraftIntakeForm(r *http.Request) (IntakeFormData, []reference.Category, error) {
	data := h.newIntakeFormData()

	categories, err := h.categoryCatalog.ListCategories(r.Context())
	if err != nil {
		return data, nil, err
	}
	data.Categories = categories

	categoryValues := r.Form["category_id"]
	quantityValues := r.Form["quantity"]
	lineCount := len(categoryValues)
	if len(quantityValues) > lineCount {
		lineCount = len(quantityValues)
	}
	if lineCount == 0 {
		return data, categories, nil
	}

	data.Lines = make([]IntakeFormLine, 0, lineCount)
	for idx := 0; idx < lineCount; idx++ {
		line := IntakeFormLine{}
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

	return data, categories, nil
}

func (h *Handlers) newIntakeFormData() IntakeFormData {
	return IntakeFormData{
		Title:              "Регистрация поступления",
		Heading:            "Регистрация поступления",
		Intro:              "Добавьте одну или несколько строк поступления для центрального штаба.",
		Lines:              []IntakeFormLine{{}},
		WorkspaceHomeLabel: "Вернуться на главную",
		WorkspaceHomeHref:  "/central/",
		LogoutVisible:      true,
	}
}

func (h *Handlers) renderIntakeForm(w http.ResponseWriter, r *http.Request, data IntakeFormData) {
	h.renderIntakeFormWithStatus(w, r, http.StatusOK, data)
}

func (h *Handlers) renderIntakeFormWithStatus(w http.ResponseWriter, r *http.Request, statusCode int, data IntakeFormData) {
	categories, err := h.categoryCatalog.ListCategories(r.Context())
	if err != nil {
		http.Error(w, "failed to load categories", http.StatusInternalServerError)
		return
	}
	data.Categories = categories
	if len(data.Lines) == 0 {
		data.Lines = []IntakeFormLine{{}}
	}

	if err := h.renderer.Render(w, statusCode, "central_intake_form", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}
