package logistics

import (
	"errors"
	"time"
)

var (
	ErrInvalidShipmentReception = errors.New("invalid shipment reception command")
	ErrShipmentAlreadyReceived  = errors.New("shipment already received")
)

type InboundPendingShipment struct {
	ID                     int64
	OriginHeadquartersID   int64
	OriginHeadquartersName string
	Status                 string
	TotalLines             int
	CreatedAt              time.Time
}

type InboundShipmentLine struct {
	ShipmentLineID   int64
	CategoryID       int64
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   *int64
}

type InboundShipmentDetail struct {
	ID                        int64
	OriginHeadquartersID      int64
	OriginHeadquartersName    string
	DestinationHeadquartersID int64
	Status                    string
	CreatedAt                 time.Time
	Lines                     []InboundShipmentLine
	HasDiscrepancy            bool
}

type ReceiveShipmentLine struct {
	ShipmentLineID int64
	ActualQuantity int64
}

type ReceiveShipmentCommand struct {
	ShipmentID                int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	Lines                     []ReceiveShipmentLine
}

type SaveShipmentReceptionLineInput struct {
	ShipmentLineID int64
	ActualQuantity int64
}

type SaveShipmentReceptionInput struct {
	ShipmentID                int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	CreatedAt                 time.Time
	Lines                     []SaveShipmentReceptionLineInput
}

type SavedShipmentReception struct {
	ReceptionID int64
	LineIDs     []int64
}

type DiscrepancyNotificationReport struct {
	Delivered             int
	SkippedMissingBinding int
	FailedDelivery        int
}

type ShipmentDiscrepancyLine struct {
	CategoryName     string
	UnitOfMeasure    string
	ExpectedQuantity int64
	ActualQuantity   int64
}

type ShipmentDiscrepancyEvent struct {
	ShipmentID                  int64
	OriginHeadquartersID        int64
	OriginHeadquartersName      string
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	ReceivedAt                  time.Time
	Lines                       []ShipmentDiscrepancyLine
}

type ReceiveShipmentResult struct {
	ShipmentID         int64
	ReceptionID        int64
	HasDiscrepancy     bool
	NotificationReport DiscrepancyNotificationReport
}
