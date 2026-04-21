package regional

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type Handlers struct {
	renderer      Renderer
	sessions      *scs.SessionManager
	shipments     ShipmentService
	stock         StockService
	distributions DistributionService
	thresholds    ThresholdService
	categories    CategoryCatalog
	replenishment ReplenishmentService
}

func NewHandlers(deps Dependencies) (*Handlers, error) {
	switch {
	case deps.Renderer == nil:
		return nil, errors.New("renderer is required")
	case deps.SessionManager == nil:
		return nil, errors.New("session manager is required")
	case deps.ShipmentService == nil:
		return nil, errors.New("regional shipment service is required")
	case deps.StockService == nil:
		return nil, errors.New("regional stock service is required")
	case deps.DistributionService == nil:
		return nil, errors.New("regional distribution service is required")
	case deps.ThresholdService == nil:
		return nil, errors.New("regional threshold service is required")
	case deps.CategoryCatalog == nil:
		return nil, errors.New("regional category catalog is required")
	case deps.ReplenishmentService == nil:
		return nil, errors.New("regional replenishment service is required")
	default:
		return &Handlers{
			renderer:      deps.Renderer,
			sessions:      deps.SessionManager,
			shipments:     deps.ShipmentService,
			stock:         deps.StockService,
			distributions: deps.DistributionService,
			thresholds:    deps.ThresholdService,
			categories:    deps.CategoryCatalog,
			replenishment: deps.ReplenishmentService,
		}, nil
	}
}

func (h *Handlers) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("GET /regional/stock", wrap(http.HandlerFunc(h.stockPage)))
	mux.Handle("GET /regional/distributions/new", wrap(http.HandlerFunc(h.distributionForm)))
	mux.Handle("POST /regional/distributions/new", wrap(http.HandlerFunc(h.distributionSubmit)))
	mux.Handle("GET /regional/thresholds", wrap(http.HandlerFunc(h.thresholdsPage)))
	mux.Handle("POST /regional/thresholds", wrap(http.HandlerFunc(h.thresholdsSubmit)))
	mux.Handle("GET /regional/replenishment", wrap(http.HandlerFunc(h.replenishmentPage)))
	mux.Handle("POST /regional/replenishment", wrap(http.HandlerFunc(h.replenishmentSubmit)))
	mux.Handle("GET /regional/shipments", wrap(http.HandlerFunc(h.shipmentListPage)))
	mux.Handle("GET /regional/shipments/{shipmentID}/receive", wrap(http.HandlerFunc(h.shipmentReceivePage)))
	mux.Handle("POST /regional/shipments/{shipmentID}/receive", wrap(http.HandlerFunc(h.shipmentReceiveSubmit)))
}

func (h *Handlers) shipmentListPage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	shipments, err := h.shipments.PendingInboundShipments(r.Context(), user.HeadquartersID)
	if err != nil {
		http.Error(w, "failed to load inbound shipments", http.StatusInternalServerError)
		return
	}

	data := PendingShipmentsPageData{
		Title:              "Входящие поставки",
		Heading:            "Входящие поставки",
		Intro:              "Здесь показаны только поставки, которые ожидают приемки в вашем региональном штабе.",
		Shipments:          shipments,
		HasShipments:       len(shipments) > 0,
		WorkspaceHomeLabel: "Вернуться в рабочую область",
		WorkspaceHomeHref:  "/regional/",
		LogoutVisible:      true,
	}

	if err := h.renderer.Render(w, http.StatusOK, "regional_shipments", data); err != nil {
		http.Error(w, "template rendering failed", http.StatusInternalServerError)
	}
}

func (h *Handlers) shipmentReceivePage(w http.ResponseWriter, r *http.Request) {
	user, ok := access.GetSessionUser(r.Context(), h.sessions)
	if !ok {
		http.Error(w, "missing session user", http.StatusUnauthorized)
		return
	}

	shipmentID, err := parsePositiveInt64(r.PathValue("shipmentID"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	detail, err := h.shipments.InboundShipmentDetail(r.Context(), shipmentID, user.HeadquartersID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "failed to load inbound shipment", http.StatusInternalServerError)
		return
	}

	if detail.Status == logistics.ShipmentStatusReceived {
		h.renderShipmentReceiveResult(w, detail, "")
		return
	}

	h.renderShipmentReceiveForm(w, detail, nil, "", http.StatusOK)
}

func parsePositiveInt64(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, errors.New("invalid id")
	}

	return parsed, nil
}
