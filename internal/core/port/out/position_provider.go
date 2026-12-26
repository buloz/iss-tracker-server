package out

import (
	"context"

	"iss-tracker-server/internal/core/domain"
)

type PositionProvider interface {
	GetPosition(ctx context.Context) (domain.Position, error)
}
