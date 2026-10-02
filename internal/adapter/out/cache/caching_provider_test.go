package cache

import (
	"context"
	"testing"
	"time"

	"iss-tracker-server/internal/core/domain"
)

type countingProvider struct {
	calls int
	pos   domain.Position
	err   error
}

func (p *countingProvider) GetPosition(_ context.Context) (domain.Position, error) {
	p.calls++
	return p.pos, p.err
}

func TestCachingProvider_ServesFromCacheWithinTTL(t *testing.T) {
	fake := &countingProvider{pos: domain.Position{Latitude: 1}}
	provider := NewCachingProvider(fake, time.Minute)

	if _, err := provider.GetPosition(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := provider.GetPosition(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fake.calls != 1 {
		t.Errorf("expected 1 call to the wrapped provider, got %d", fake.calls)
	}
}

func TestCachingProvider_RefreshesAfterTTLExpires(t *testing.T) {
	fake := &countingProvider{pos: domain.Position{Latitude: 1}}
	provider := NewCachingProvider(fake, time.Millisecond)

	if _, err := provider.GetPosition(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := provider.GetPosition(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fake.calls != 2 {
		t.Errorf("expected 2 calls to the wrapped provider, got %d", fake.calls)
	}
}

func TestCachingProvider_DoesNotCacheErrors(t *testing.T) {
	fake := &countingProvider{err: context.DeadlineExceeded}
	provider := NewCachingProvider(fake, time.Minute)

	if _, err := provider.GetPosition(context.Background()); err == nil {
		t.Fatal("expected an error, got nil")
	}
	if _, err := provider.GetPosition(context.Background()); err == nil {
		t.Fatal("expected an error on second call, got nil")
	}

	if fake.calls != 2 {
		t.Errorf("expected errors not to be cached (2 calls), got %d", fake.calls)
	}
}
