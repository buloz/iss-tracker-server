// Package cache provides a decorating out.PositionProvider adapter: it
// wraps another PositionProvider and serves recent results from memory
// instead of calling the wrapped one on every request.
package cache

import (
	"context"
	"sync"
	"time"

	"iss-tracker-server/internal/core/domain"
	"iss-tracker-server/internal/core/port/out"
)

type CachingProvider struct {
	next out.PositionProvider
	ttl  time.Duration

	mu      sync.Mutex
	cached  domain.Position
	expiry  time.Time
	hasData bool
}

func NewCachingProvider(next out.PositionProvider, ttl time.Duration) *CachingProvider {
	return &CachingProvider{next: next, ttl: ttl}
}

func (c *CachingProvider) GetPosition(ctx context.Context) (domain.Position, error) {
	c.mu.Lock()
	if c.hasData && time.Now().Before(c.expiry) {
		pos := c.cached
		c.mu.Unlock()
		return pos, nil
	}
	c.mu.Unlock()

	pos, err := c.next.GetPosition(ctx)
	if err != nil {
		return domain.Position{}, err
	}

	c.mu.Lock()
	c.cached = pos
	c.expiry = time.Now().Add(c.ttl)
	c.hasData = true
	c.mu.Unlock()

	return pos, nil
}
