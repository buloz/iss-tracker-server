package in

import (
	"context"

	"iss-tracker-server/internal/core/domain"
)

// GetPositionUseCase is the inbound port: what driving adapters (e.g. HTTP)
// can ask of the domain.
type GetPositionUseCase interface {
	GetPosition(ctx context.Context) (domain.Position, error)
}
