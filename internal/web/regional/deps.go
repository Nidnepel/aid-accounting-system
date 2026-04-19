package regional

import (
	"context"
	"net/http"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type ShipmentService interface {
	PendingInboundShipments(ctx context.Context, headquartersID int64) ([]logistics.InboundPendingShipment, error)
	InboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (logistics.InboundShipmentDetail, error)
	ReceiveShipment(ctx context.Context, command logistics.ReceiveShipmentCommand) (logistics.ReceiveShipmentResult, error)
}

type Renderer interface {
	Render(w http.ResponseWriter, statusCode int, name string, data any) error
}

type Dependencies struct {
	Renderer        Renderer
	SessionManager  *scs.SessionManager
	ShipmentService ShipmentService
}
