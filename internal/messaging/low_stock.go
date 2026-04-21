package messaging

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
)

type LowStockNotificationReport = distribution.LowStockNotificationReport

type RegionalRecipientRepository interface {
	ListRegionalAdminsByHeadquarters(ctx context.Context, headquartersID int64) ([]access.UserAccount, error)
}

type LowStockNotifier struct {
	recipients RegionalRecipientRepository
	transport  VKTransport
	logger     *slog.Logger
}

func NewLowStockNotifier(
	recipients RegionalRecipientRepository,
	transport VKTransport,
	logger *slog.Logger,
) *LowStockNotifier {
	if logger == nil {
		logger = slog.Default()
	}

	return &LowStockNotifier{
		recipients: recipients,
		transport:  transport,
		logger:     logger,
	}
}

func (n *LowStockNotifier) NotifyLowStock(
	ctx context.Context,
	event distribution.LowStockAlertEvent,
) (LowStockNotificationReport, error) {
	recipients, err := n.recipients.ListRegionalAdminsByHeadquarters(ctx, event.HeadquartersID)
	if err != nil {
		return LowStockNotificationReport{}, fmt.Errorf("load low-stock recipients: %w", err)
	}

	report := LowStockNotificationReport{}
	message := formatLowStockMessage(event)
	var sendErrors []string

	for _, recipient := range recipients {
		if recipient.VKPeerID == nil {
			report.SkippedMissingBinding++
			n.logger.Warn("skip low-stock notification without vk_peer_id", "user_id", recipient.ID, "login", recipient.Login)
			continue
		}
		if n.transport == nil {
			report.FailedDelivery++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: transport is not configured", *recipient.VKPeerID))
			n.logger.Error("failed to send low-stock notification", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", "transport is not configured")
			continue
		}

		if err := n.transport.SendMessage(ctx, *recipient.VKPeerID, message); err != nil {
			report.FailedDelivery++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: %v", *recipient.VKPeerID, err))
			n.logger.Error("failed to send low-stock notification", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", err)
			continue
		}

		report.Delivered++
	}

	if len(sendErrors) > 0 {
		return report, fmt.Errorf("send low-stock notifications: %s", strings.Join(sendErrors, "; "))
	}

	return report, nil
}

func formatLowStockMessage(event distribution.LowStockAlertEvent) string {
	lines := []string{
		fmt.Sprintf("Зафиксирован низкий остаток для штаба ID %d.", event.HeadquartersID),
		"Порог остатка достигнут или превышен вниз по следующим категориям:",
	}

	for _, line := range event.Lines {
		lines = append(lines, fmt.Sprintf(
			"- %s: сейчас %d %s, порог %d %s.",
			line.CategoryName,
			line.CurrentQuantity,
			line.UnitOfMeasure,
			line.ThresholdQuantity,
			line.UnitOfMeasure,
		))
	}

	return strings.Join(lines, "\n")
}
