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
			v, err := cache.read(t.Context(), "2026-03", load)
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
