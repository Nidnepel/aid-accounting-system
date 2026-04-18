package central

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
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

type Renderer interface {
	Render(w http.ResponseWriter, statusCode int, name string, data any) error
}

type Handlers struct {
	renderer        Renderer
	sessions        *scs.SessionManager
	stock           StockService
	intakes         IntakeService
	categoryCatalog CategoryCatalog
}

type Dependencies struct {
	Renderer        Renderer
	SessionManager  *scs.SessionManager
	StockService    StockService
	IntakeService   IntakeService
	CategoryCatalog CategoryCatalog
}

type StockPageData struct {
	Title   string
	Heading string
	Intro   string
	Success string
	Rows    []inventory.CentralStockRow
	HasRows bool
}

type IntakeFormData struct {
	Title              string
	Heading            string
	Intro              string
	Categories         []reference.Category
	SelectedCategoryID int64
	Quantity           int64
	Error              string
}

type IntakeConfirmData struct {
	Title         string
	Heading       string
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
	default:
		return &Handlers{
			renderer:        deps.Renderer,
			sessions:        deps.SessionManager,
			stock:           deps.StockService,
			intakes:         deps.IntakeService,
			categoryCatalog: deps.CategoryCatalog,
		}, nil
	}
}

func (h *Handlers) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("GET /central/stock", wrap(http.HandlerFunc(h.stockPage)))
	mux.Handle("GET /central/intake", wrap(http.HandlerFunc(h.intakeForm)))
	mux.Handle("POST /central/intake", wrap(http.HandlerFunc(h.intakeSubmit)))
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
		Title:   "Central stock",
		Heading: "Central stock",
		Intro:   "Current stock is derived from the movement ledger for the central headquarters only.",
		Rows:    rows,
		HasRows: len(rows) > 0,
	}
	if r.URL.Query().Get("intake") == "created" {
		data.Success = "Intake registered and stock refreshed."
	}

	if err := h.renderer.Render(w, http.StatusOK, "central_stock", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) intakeForm(w http.ResponseWriter, r *http.Request) {
	h.renderIntakeForm(w, r, IntakeFormData{
		Title:   "Register intake",
		Heading: "Register central intake",
		Intro:   "Add aid to the central headquarters by category and quantity.",
	})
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

	formData, category, err := h.parseIntakeForm(r)
	if err != nil {
		formData.Error = err.Error()
		h.renderIntakeFormWithStatus(w, r, http.StatusBadRequest, formData)
		return
	}

	if r.FormValue("confirm") != "yes" {
		if err := h.renderer.Render(w, http.StatusOK, "central_intake_confirm", IntakeConfirmData{
			Title:         "Confirm intake",
			Heading:       "Confirm central intake",
			CategoryID:    category.ID,
			Category:      category.Name,
			UnitOfMeasure: category.UnitOfMeasure,
			Quantity:      formData.Quantity,
		}); err != nil {
			http.Error(w, "template rendering failed", http.StatusInternalServerError)
		}
		return
	}

	_, err = h.intakes.RegisterIntake(r.Context(), logistics.RegisterIntakeCommand{
		ActorUserID:           user.ID,
		CentralHeadquartersID: user.HeadquartersID,
		Lines: []logistics.RegisterIntakeLine{
			{CategoryID: category.ID, Quantity: formData.Quantity},
		},
	})
	if err != nil {
		formData.Error = "Failed to register intake."
		h.renderIntakeFormWithStatus(w, r, http.StatusInternalServerError, formData)
		return
	}

	http.Redirect(w, r, "/central/stock?intake=created", http.StatusSeeOther)
}

func (h *Handlers) parseIntakeForm(r *http.Request) (IntakeFormData, reference.Category, error) {
	data := IntakeFormData{
		Title:   "Register intake",
		Heading: "Register central intake",
		Intro:   "Add aid to the central headquarters by category and quantity.",
	}

	categories, err := h.categoryCatalog.ListCategories(r.Context())
	if err != nil {
		return data, reference.Category{}, errors.New("failed to load categories")
	}
	data.Categories = categories

	categoryID, err := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	if err != nil || categoryID <= 0 {
		return data, reference.Category{}, errors.New("Select a category.")
	}
	data.SelectedCategoryID = categoryID

	quantity, err := strconv.ParseInt(r.FormValue("quantity"), 10, 64)
	if err != nil || quantity <= 0 {
		return data, reference.Category{}, errors.New("Quantity must be a positive number.")
	}
	data.Quantity = quantity

	for _, category := range categories {
		if category.ID == categoryID {
			return data, category, nil
		}
	}

	return data, reference.Category{}, errors.New("Selected category is not available.")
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

	if err := h.renderer.Render(w, statusCode, "central_intake_form", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}
