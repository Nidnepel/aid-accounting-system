package regional

import "github.com/Nidnepel/aid-accounting-system/internal/logistics"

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
