package service

import (
	"context"
	"errors"
	"testing"

	"iss-tracker-server/internal/core/domain"
)

type stubProvider struct {
	pos domain.Position
	err error
}

func (s *stubProvider) GetPosition(ctx context.Context) (domain.Position, error) {
	return s.pos, s.err
}

func TestPositionService_GetPosition_DelegatesToProvider(t *testing.T) {
	want := domain.Position{Latitude: 10.5, Longitude: -20.25}
	svc := NewPositionService(&stubProvider{pos: want})

	got, err := svc.GetPosition(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPositionService_GetPosition_PropagatesProviderError(t *testing.T) {
	boom := errors.New("upstream unavailable")
	svc := NewPositionService(&stubProvider{err: boom})

	_, err := svc.GetPosition(context.Background())
	if !errors.Is(err, boom) {
		t.Errorf("expected error %v, got %v", boom, err)
	}
}
