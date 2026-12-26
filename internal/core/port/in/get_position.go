package in

import (
	"context"

	"iss-tracker-server/internal/core/domain"
)

type GetPositionUseCase interface {
	GetPosition(ctx context.Context) (domain.Position, error)
}
