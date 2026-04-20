package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
)

var (
	ErrInvalidReplenishmentRequest        = errors.New("invalid replenishment request")
	ErrNoReachableReplenishmentRecipients = errors.New("no reachable replenishment recipients")
	ErrReplenishmentDeliveryFailed        = errors.New("replenishment delivery failed")
)

type ReplenishmentLine struct {
	CategoryID    int64
	CategoryName  string
	UnitOfMeasure string
	Quantity      int64
}

type SendReplenishmentCommand struct {
	RegionalHeadquartersID int64
	Lines                  []ReplenishmentLine
}

type SendReplenishmentResult struct {
	TotalRecipients       int
	DeliveredRecipients   int
	SkippedMissingBinding int
	FailedRecipients      int
}

type ReplenishmentRecipientRepository interface {
	ListCentralAdminsAtCentralHeadquarters(ctx context.Context) ([]access.UserAccount, error)
}

type ReplenishmentSender struct {
	recipients ReplenishmentRecipientRepository
	transport  VKTransport
	logger     *slog.Logger
}

func NewReplenishmentSender(
	recipients ReplenishmentRecipientRepository,
	transport VKTransport,
	logger *slog.Logger,
) *ReplenishmentSender {
	if logger == nil {
		logger = slog.Default()
	}

	return &ReplenishmentSender{
		recipients: recipients,
		transport:  transport,
		logger:     logger,
	}
}

func (s *ReplenishmentSender) SendReplenishment(
	ctx context.Context,
	command SendReplenishmentCommand,
) (SendReplenishmentResult, error) {
	if err := validateReplenishmentCommand(command); err != nil {
		return SendReplenishmentResult{}, err
	}

	recipients, err := s.recipients.ListCentralAdminsAtCentralHeadquarters(ctx)
	if err != nil {
		return SendReplenishmentResult{}, fmt.Errorf("load replenishment recipients: %w", err)
	}

	result := SendReplenishmentResult{
		TotalRecipients: len(recipients),
	}
	message := formatReplenishmentMessage(command)
	var sendErrors []string
	reachableRecipients := 0

	for _, recipient := range recipients {
		if recipient.VKPeerID == nil {
			result.SkippedMissingBinding++
			s.logger.Warn("skip replenishment recipient without vk_peer_id", "user_id", recipient.ID, "login", recipient.Login)
			continue
		}

		reachableRecipients++
		if s.transport == nil {
			result.FailedRecipients++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: transport is not configured", *recipient.VKPeerID))
			s.logger.Error("failed to send replenishment message", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", "transport is not configured")
			continue
		}

		if err := s.transport.SendMessage(ctx, *recipient.VKPeerID, message); err != nil {
			result.FailedRecipients++
			sendErrors = append(sendErrors, fmt.Sprintf("peer %d: %v", *recipient.VKPeerID, err))
			s.logger.Error("failed to send replenishment message", "user_id", recipient.ID, "peer_id", *recipient.VKPeerID, "error", err)
			continue
		}

		result.DeliveredRecipients++
	}

	if reachableRecipients == 0 {
		return result, ErrNoReachableReplenishmentRecipients
	}

	if len(sendErrors) > 0 {
		return result, fmt.Errorf("%w: %s", ErrReplenishmentDeliveryFailed, strings.Join(sendErrors, "; "))
	}

	return result, nil
}

func validateReplenishmentCommand(command SendReplenishmentCommand) error {
	if command.RegionalHeadquartersID <= 0 {
		return ErrInvalidReplenishmentRequest
	}
	if len(command.Lines) == 0 {
		return ErrInvalidReplenishmentRequest
	}

	for _, line := range command.Lines {
		if line.CategoryID <= 0 || strings.TrimSpace(line.CategoryName) == "" || strings.TrimSpace(line.UnitOfMeasure) == "" || line.Quantity <= 0 {
			return ErrInvalidReplenishmentRequest
		}
	}

	return nil
}

func formatReplenishmentMessage(command SendReplenishmentCommand) string {
	lines := []string{
		fmt.Sprintf("Запрос пополнения от регионального штаба ID %d.", command.RegionalHeadquartersID),
		"Нужно пополнение по следующим категориям:",
	}

	for _, line := range command.Lines {
		lines = append(lines, fmt.Sprintf("- %s: %d %s.", line.CategoryName, line.Quantity, line.UnitOfMeasure))
	}

	return strings.Join(lines, "\n")
}
