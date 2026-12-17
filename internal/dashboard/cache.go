package dashboard

import (
	"context"
	"time"

	"github.com/prodzombie/shored"
)

type snapshot[T any] struct {
	value T
	at    time.Time
}

type cache[T any] struct {
	entries *shored.Cache[snapshot[T]]
	now     func() time.Time
}

func newCache[T any](clock shored.Clock) *cache[T] {
	return &cache[T]{entries: shored.New[snapshot[T]](shored.WithClock(clock)), now: clock.Now}
}

func (c *cache[T]) read(ctx context.Context, key string, load func(context.Context) (T, error)) (snapshot[T], error) {
	return c.entries.GetOrLoad(ctx, key, func(ctx context.Context) (snapshot[T], error) {
		v, err := load(ctx)
		return snapshot[T]{value: v, at: c.now()}, err
	})
}
