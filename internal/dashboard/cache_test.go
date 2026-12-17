package dashboard

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prodzombie/shored/fakeclock"
)

func TestSharedLoad(t *testing.T) {
	clock := fakeclock.New(time.Date(2026, 3, 14, 9, 0, 0, 0, time.UTC))
	cache := newCache[int](clock)
	var calls atomic.Int32
	start := make(chan struct{})
	load := func(context.Context) (int, error) {
		calls.Add(1)
		<-start
		return 42, nil
	}
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			v, err := cache.read(t.Context(), "2026-03", current, load)
			if err != nil || v.value != 42 || v.at != clock.Now() {
				t.Errorf("got %+v, %v", v, err)
			}
		})
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("%d upstream calls", calls.Load())
	}
}

func TestStaleWindows(t *testing.T) {
	for _, tc := range []struct {
		name        string
		policy      policy
		ttl, maxAge time.Duration
	}{
		{"current", current, 5 * time.Minute, 24 * time.Hour},
		{"past", historical, 6 * time.Hour, 72 * time.Hour},
		{"categories", labels, time.Hour, 24 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			clock := fakeclock.New(start)
			c := newCache[int](clock)
			calls := 0
			get := func() (snapshot[int], error) {
				return c.read(t.Context(), "x", tc.policy, func(context.Context) (int, error) {
					calls++
					if calls > 1 {
						return 77, context.DeadlineExceeded
					}
					return 42, nil
				})
			}
			if _, err := get(); err != nil {
				t.Fatal(err)
			}
			clock.Advance(tc.ttl / 2)
			if v, err := get(); err != nil || v.stale || v.value != 42 || calls != 1 {
				t.Fatalf("warm: %+v, %v", v, err)
			}
			clock.Advance(tc.ttl/2 + time.Second)
			if v, err := get(); err != nil || !v.stale || v.value != 42 || v.at != start || calls != 2 {
				t.Fatalf("fallback: %+v, %v", v, err)
			}
			clock.Advance(tc.maxAge - tc.ttl)
			if _, err := get(); err == nil {
				t.Error("served past max age")
			}
		})
	}
}
