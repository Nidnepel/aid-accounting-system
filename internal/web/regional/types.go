package regional

import (
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type StockPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Warning              string
	Rows                 []inventory.RegionalStockRow
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type DistributionFormRow struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	AvailableQuantity int64
	RequestedQuantity int64
}

type DistributionFormData struct {
	Title                string
	Heading              string
	Intro                string
	Error                string
	Rows                 []DistributionFormRow
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type DistributionConfirmData struct {
	Title                string
	Heading              string
	Intro                string
	Rows                 []DistributionFormRow
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type ThresholdPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Error                string
	Rows                 []reference.ThresholdSetting
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type ReplenishmentFormRow struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	RequestedQuantity string
}

type ReplenishmentPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Error                string
	Rows                 []ReplenishmentFormRow
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type PendingShipmentsPageData struct {
	Title                string
	Heading              string
	Intro                string
	Shipments            []logistics.InboundPendingShipment
	HasShipments         bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type ShipmentReceiveLineView struct {
	ShipmentLineID   int64
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   int64
}

type ShipmentReceivePageData struct {
	Title                string
	Heading              string
	Intro                string
	Error                string
	Success              string
	Warning              string
	ShipmentID           int64
	OriginHeadquarters   string
	StatusLabel          string
	Lines                []ShipmentReceiveLineView
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type receiveDraft struct {
	lines []logistics.ReceiveShipmentLine
}
