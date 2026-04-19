package messaging

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type NotificationReport = logistics.DiscrepancyNotificationReport

type RecipientRepository interface {
	ListCentralAdminsByHeadquarters(ctx context.Context, headquartersID int64) ([]access.UserAccount, error)
}

type VKTransport interface {
	SendMessage(ctx context.Context, peerID int64, message string) error
}

type DiscrepancyNotifier struct {
	recipients RecipientRepository
	transport  VKTransport
	logger     *slog.Logger
}

func NewDiscrepancyNotifier(
	recipients RecipientRepository,
	transport VKTransport,
	logger *slog.Logger,
) *DiscrepancyNotifier {
	if logger == nil {
		logger = slog.Default()
	}

	return &DiscrepancyNotifier{
		recipients: recipients,
		transport:  transport,
		logger:     logger,
	}
}

func (n *DiscrepancyNotifier) NotifyShipmentDiscrepancy(
	ctx context.Context,
	event logistics.ShipmentDiscrepancyEvent,
) (NotificationReport, error) {
	recipients, err := n.recipients.ListCentralAdminsByHeadquarters(ctx, event.OriginHeadquartersID)
	if err != nil {
		return NotificationReport{}, fmt.Errorf("load discrepancy recipients: %w", err)
	}

	report := NotificationReport{}
	message := formatDiscrepancyMessage(event)
	var sendErrors []string

	for _, recipient := range recipients {
		if recipient.VKPeerID == nil {
			report.SkippedMissingBinding++
			n.logger.Warn("skip discrepancy notification without vk_peer_id", "user_id", recipient.ID, "login", recipient.Login)
			continue
		}
		if n.transport == nil {
			report.FailedDelivery++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: transport is not configured", *recipient.VKPeerID))
			n.logger.Error("failed to send discrepancy notification", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", "transport is not configured")
			continue
		}

		if err := n.transport.SendMessage(ctx, *recipient.VKPeerID, message); err != nil {
			report.FailedDelivery++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: %v", *recipient.VKPeerID, err))
			n.logger.Error("failed to send discrepancy notification", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", err)
			continue
		}

		report.Delivered++
	}

	if len(sendErrors) > 0 {
		return report, fmt.Errorf("send discrepancy notifications: %s", strings.Join(sendErrors, "; "))
	}

	return report, nil
}

func formatDiscrepancyMessage(event logistics.ShipmentDiscrepancyEvent) string {
	lines := []string{
		fmt.Sprintf("Зафиксировано расхождение по поставке №%d.", event.ShipmentID),
		fmt.Sprintf("Центральный штаб: %s.", event.OriginHeadquartersName),
		fmt.Sprintf("Региональный штаб ID: %d.", event.DestinationHeadquartersID),
		"Фактически принято меньше отправленного по следующим строкам:",
	}

	for _, line := range event.Lines {
		lines = append(lines, fmt.Sprintf(
			"- %s: ожидалось %d %s, принято %d %s.",
			line.CategoryName,
			line.ExpectedQuantity,
			line.UnitOfMeasure,
			line.ActualQuantity,
			line.UnitOfMeasure,
		))
	}

	return strings.Join(lines, "\n")
}
