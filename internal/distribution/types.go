package distribution

import (
	"errors"
	"time"
)

var (
	ErrInvalidDistribution = errors.New("invalid distribution command")
	ErrInsufficientStock   = errors.New("insufficient stock")
)

type AvailableStockRow struct {
	CategoryID int64
	Quantity   int64
}

type CreateDistributionLine struct {
	CategoryID int64
	Quantity   int64
}

type CreateDistributionCommand struct {
	ActorUserID            int64
	RegionalHeadquartersID int64
	Lines                  []CreateDistributionLine
}

type CreateDistributionResult struct {
	DistributionID     int64
	LowStockTriggered  bool
	NotificationReport LowStockNotificationReport
}

type SaveDistributionLineInput struct {
	CategoryID int64
	Quantity   int64
}

type SaveDistributionInput struct {
	HeadquartersID int64
	ActorUserID    int64
	CreatedAt      time.Time
	Lines          []SaveDistributionLineInput
}

type SavedDistribution struct {
	DistributionID int64
	LineIDs        []int64
}

type LowStockThresholdSetting struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	ThresholdQuantity int64
}

type LowStockAlertLine struct {
	CategoryID        int64
	CategoryName      string
	UnitOfMeasure     string
	CurrentQuantity   int64
	ThresholdQuantity int64
}

type LowStockAlertEvent struct {
	HeadquartersID int64
	TriggeredAt    time.Time
	Lines          []LowStockAlertLine
}

type LowStockNotificationReport struct {
	Delivered             int
	SkippedMissingBinding int
	FailedDelivery        int
}
