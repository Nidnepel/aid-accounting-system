package smoke

import (
	"context"
	"database/sql"

	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type noopRegionalShipmentService struct{}

func (noopRegionalShipmentService) PendingInboundShipments(_ context.Context, headquartersID int64) ([]logistics.InboundPendingShipment, error) {
	return nil, nil
}

func (noopRegionalShipmentService) InboundShipmentDetail(_ context.Context, shipmentID, destinationHeadquartersID int64) (logistics.InboundShipmentDetail, error) {
	return logistics.InboundShipmentDetail{}, sql.ErrNoRows
}

func (noopRegionalShipmentService) ReceiveShipment(_ context.Context, command logistics.ReceiveShipmentCommand) (logistics.ReceiveShipmentResult, error) {
	return logistics.ReceiveShipmentResult{}, sql.ErrNoRows
}
