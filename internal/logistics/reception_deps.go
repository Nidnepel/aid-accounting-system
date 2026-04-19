package logistics

import "context"

type InboundShipmentRepository interface {
	ListInboundPendingShipments(ctx context.Context, headquartersID int64) ([]InboundPendingShipment, error)
	FindInboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (InboundShipmentDetail, error)
	FinalizeShipmentReception(ctx context.Context, input SaveShipmentReceptionInput) (SavedShipmentReception, error)
}

type ShipmentDiscrepancyNotifier interface {
	NotifyShipmentDiscrepancy(ctx context.Context, event ShipmentDiscrepancyEvent) (DiscrepancyNotificationReport, error)
}
