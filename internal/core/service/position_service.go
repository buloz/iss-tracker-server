package service

import (
	"context"

	"iss-tracker-server/internal/core/domain"
	"iss-tracker-server/internal/core/port/out"
)

// PositionService implements the GetPositionUseCase inbound port by
// delegating to whichever PositionProvider (outbound port) it was given.
type PositionService struct {
	provider out.PositionProvider
}

func NewPositionService(provider out.PositionProvider) *PositionService {
	return &PositionService{provider: provider}
}

func (s *PositionService) GetPosition(ctx context.Context) (domain.Position, error) {
	return s.provider.GetPosition(ctx)
}
