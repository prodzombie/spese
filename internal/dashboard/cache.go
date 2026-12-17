package dashboard

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/prodzombie/shored"
)

type policy struct{ ttl, maxAge time.Duration }

var (
	current    = policy{5 * time.Minute, 24 * time.Hour}
	historical = policy{6 * time.Hour, 72 * time.Hour}
	labels     = policy{time.Hour, 24 * time.Hour}
)

type snapshot[T any] struct {
	value       T
	at          time.Time
	stale       bool
	invalidated *atomic.Bool
}

type cache[T any] struct {
	entries *shored.Cache[snapshot[T]]
	now     func() time.Time
}

func newCache[T any](clock shored.Clock) *cache[T] {
	logger := slog.Default()
	report := func(event string) func(context.Context, string) {
		return func(context.Context, string) { logger.Debug("shored", "event", event) }
	}
	failed := func(context.Context, string, error) { logger.Warn("shored", "event", "load failed") }
	events := shored.Events{
		Hit: report("hit"), Miss: report("miss"), LoadSuccess: report("loaded"), LoadError: failed,
		BackgroundLoadSuccess: report("background loaded"), BackgroundLoadError: failed, StaleIfError: report("stale"),
	}
	opts := []shored.Option{shored.WithCapacity(64), shored.WithSyncEvents(), shored.WithEvents(events)}
	now := time.Now
	if clock != nil {
		opts = append(opts, shored.WithClock(clock))
		now = clock.Now
	}
	return &cache[T]{entries: shored.New[snapshot[T]](opts...), now: now}
}

func (c *cache[T]) read(ctx context.Context, key string, p policy, load func(context.Context) (T, error)) (snapshot[T], error) {
	var refresh float64
	if p == current {
		refresh = 0.8
	}
	s, err := c.entries.GetOrLoad(ctx, key, func(ctx context.Context) (snapshot[T], error) {
		v, err := load(ctx)
		return snapshot[T]{value: v, at: c.now(), invalidated: new(atomic.Bool)}, err
	}, shored.WithTTL(p.ttl), shored.WithRefreshAfter(refresh), shored.WithFallbackAfter(1500*time.Millisecond), shored.WithStaleIfError(p.maxAge, 30*time.Second))
	s.stale = err == nil && (s.invalidated.Load() || c.now().Sub(s.at) > p.ttl)
	return s, err
}

// Shored can serve a fallback during the retry window even before its original TTL.
func (c *cache[T]) expire(ctx context.Context, key string) {
	if s, ok, _ := c.entries.Get(ctx, key); ok {
		s.invalidated.Store(true)
		_ = c.entries.Expire(ctx, key)
	}
}
