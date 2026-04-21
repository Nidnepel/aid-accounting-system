package smoke

import (
	"context"

	"github.com/Nidnepel/aid-accounting-system/internal/messaging"
)

type noopRegionalReplenishmentService struct{}

func (noopRegionalReplenishmentService) SendReplenishment(_ context.Context, command messaging.SendReplenishmentCommand) (messaging.SendReplenishmentResult, error) {
	return messaging.SendReplenishmentResult{}, nil
}
