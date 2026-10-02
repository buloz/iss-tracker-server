package out

import (
	"context"

	"iss-tracker-server/internal/core/domain"
)

// PositionProvider is the outbound port: whatever the domain needs in order
// to obtain an ISS position, with no assumption about how that happens.
type PositionProvider interface {
	GetPosition(ctx context.Context) (domain.Position, error)
}
