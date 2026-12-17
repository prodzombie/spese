package dashboard

import (
	"context"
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
	value T
	at    time.Time
	stale bool
}

type cache[T any] struct {
	entries *shored.Cache[snapshot[T]]
	now     func() time.Time
}

func newCache[T any](clock shored.Clock) *cache[T] {
	return &cache[T]{entries: shored.New[snapshot[T]](shored.WithClock(clock)), now: clock.Now}
}

func (c *cache[T]) read(ctx context.Context, key string, p policy, load func(context.Context) (T, error)) (snapshot[T], error) {
	s, err := c.entries.GetOrLoad(ctx, key, func(ctx context.Context) (snapshot[T], error) {
		v, err := load(ctx)
		return snapshot[T]{value: v, at: c.now()}, err
	}, shored.WithTTL(p.ttl), shored.WithStaleIfError(p.maxAge, 30*time.Second))
	s.stale = c.now().Sub(s.at) > p.ttl
	return s, err
}
