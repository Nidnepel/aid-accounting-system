package logistics

import "context"

type ShipmentRepository interface {
	SaveShipment(ctx context.Context, input SaveShipmentInput) (SavedShipment, error)
	ListPendingShipments(ctx context.Context, originHeadquartersID int64) ([]PendingShipment, error)
	FindShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (ShipmentDetail, error)
}

type ShipmentStockRepository interface {
	ListAvailableStock(ctx context.Context, headquartersID int64) ([]AvailableStockRow, error)
}
