package logistics

import (
	"errors"
	"time"
)

var (
	ErrInvalidShipment      = errors.New("invalid shipment command")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrInvalidShipmentScope = errors.New("invalid shipment scope")
)

const (
	ShipmentStatusPending  = "pending"
	ShipmentStatusReceived = "received"
)

type AvailableStockRow struct {
	CategoryID int64
	Quantity   int64
}

type CreateShipmentLine struct {
	CategoryID int64
	Quantity   int64
}

type CreateShipmentCommand struct {
	ActorUserID               int64
	OriginHeadquartersID      int64
	DestinationHeadquartersID int64
	Lines                     []CreateShipmentLine
}

type CreateShipmentResult struct {
	ShipmentID int64
}

type SaveShipmentLineInput struct {
	CategoryID int64
	Quantity   int64
}

type SaveShipmentInput struct {
	OriginHeadquartersID      int64
	DestinationHeadquartersID int64
	ActorUserID               int64
	Status                    string
	CreatedAt                 time.Time
	Lines                     []SaveShipmentLineInput
}

type SavedShipment struct {
	ShipmentID int64
	LineIDs    []int64
}

type PendingShipment struct {
	ID                          int64
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	Status                      string
	TotalLines                  int
	CreatedAt                   time.Time
}

type ShipmentDetailLine struct {
	CategoryID    int64
	CategoryName  string
	UnitOfMeasure string
	Quantity      int64
}

type ShipmentDetail struct {
	ID                          int64
	OriginHeadquartersID        int64
	DestinationHeadquartersID   int64
	DestinationHeadquartersName string
	Status                      string
	CreatedAt                   time.Time
	Lines                       []ShipmentDetailLine
}
