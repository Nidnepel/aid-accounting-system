package regional

import (
	"context"
	"net/http"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type ShipmentService interface {
	PendingInboundShipments(ctx context.Context, headquartersID int64) ([]logistics.InboundPendingShipment, error)
	InboundShipmentDetail(ctx context.Context, shipmentID, destinationHeadquartersID int64) (logistics.InboundShipmentDetail, error)
	ReceiveShipment(ctx context.Context, command logistics.ReceiveShipmentCommand) (logistics.ReceiveShipmentResult, error)
}

type StockService interface {
	RegionalStock(ctx context.Context, headquartersID int64) ([]inventory.RegionalStockRow, error)
}

type DistributionService interface {
	CreateDistribution(ctx context.Context, command distribution.CreateDistributionCommand) (distribution.CreateDistributionResult, error)
}

type ThresholdService interface {
	ThresholdSettings(ctx context.Context, headquartersID int64) ([]reference.ThresholdSetting, error)
	ReplaceThresholds(ctx context.Context, headquartersID int64, rows []reference.SaveThresholdInput) error
}

type CategoryCatalog interface {
	ListCategories(ctx context.Context) ([]reference.Category, error)
}

type ReplenishmentService interface {
	SendReplenishment(ctx context.Context, command messaging.SendReplenishmentCommand) (messaging.SendReplenishmentResult, error)
}

type Renderer interface {
	Render(w http.ResponseWriter, statusCode int, name string, data any) error
}

type Dependencies struct {
	Renderer             Renderer
	SessionManager       *scs.SessionManager
	ShipmentService      ShipmentService
	StockService         StockService
	DistributionService  DistributionService
	ThresholdService     ThresholdService
	CategoryCatalog      CategoryCatalog
	ReplenishmentService ReplenishmentService
}
