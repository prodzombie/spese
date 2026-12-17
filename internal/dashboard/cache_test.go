package dashboard

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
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

func TestManualRefresh(t *testing.T) {
	clock := fakeclock.New(time.Now())
	c := newCache[int](clock)
	value := 1
	load := func(context.Context) (int, error) {
		if value < 0 {
			return value, context.DeadlineExceeded
		}
		return value, nil
	}
	read := func(want int, stale bool) {
		t.Helper()
		v, err := c.read(t.Context(), "2025-11", historical, load)
		if err != nil || v.value != want || v.stale != stale {
			t.Fatalf("got %+v, %v", v, err)
		}
	}
	read(1, false)
	value = -1
	c.expire(t.Context(), "2025-11")
	read(1, true)
	read(1, true)
	value = 2
	c.expire(t.Context(), "2025-11")
	read(2, false)
	read(2, false)
}

func TestSlowRead(t *testing.T) {
	clock := fakeclock.New(time.Now())
	c := newCache[int](clock)
	ctx := t.Context()
	const key = "x"
	if _, err := c.read(ctx, key, current, func(context.Context) (int, error) { return 1, nil }); err != nil {
		t.Fatal(err)
	}
	clock.Advance(6 * time.Minute)
	pending := make(chan struct{})
	result := make(chan snapshot[int], 1)
	go func() {
		v, _ := c.read(ctx, key, current, func(context.Context) (int, error) { <-pending; return 2, nil })
		result <- v
	}()
	clock.WaitForTimers(2)
	clock.Advance(2 * time.Second)
	select {
	case v := <-result:
		if v.value != 1 || !v.stale {
			t.Errorf("want stale, got %+v", v)
		}
	case <-time.After(time.Second):
		t.Error("did not return fallback")
	}
	close(pending)
	deadline := time.Now().Add(time.Second)
	for {
		v, _, _ := c.entries.Get(ctx, key)
		if v.value == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("background result not stored")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRefreshBeforeExpiry(t *testing.T) {
	start := time.Now()
	clock := fakeclock.New(start)
	c := newCache[int](clock)
	loaded := make(chan int, 2)
	load := func(context.Context) (int, error) {
		if clock.Now() == start {
			return 1, nil
		}
		loaded <- 2
		return 2, nil
	}
	if _, err := c.read(t.Context(), "today", current, load); err != nil {
		t.Fatal(err)
	}
	clock.Advance(4*time.Minute + time.Second)
	v, err := c.read(t.Context(), "today", current, load)
	if err != nil || v.value != 1 || v.stale {
		t.Fatalf("expected fresh value: %+v %v", v, err)
	}
	select {
	case <-loaded:
	case <-time.After(time.Second):
		t.Error("expected background refresh")
	}
}

func TestCapacity(t *testing.T) {
	c := newCache[int](fakeclock.New(time.Now()))
	ctx := t.Context()
	for i := range 70 {
		if _, err := c.read(ctx, time.Date(2019, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format("2006-01"), historical, func(context.Context) (int, error) { return i, nil }); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	for i := range 70 {
		if _, ok, _ := c.entries.Get(ctx, time.Date(2019, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")); ok {
			count++
		}
	}
	if count != 64 {
		t.Errorf("%d resident months, want 64", count)
	}
}

func TestCacheDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(before)
	c := newCache[int](fakeclock.New(time.Now()))
	ctx := t.Context()
	get := func(key string) {
		_, _ = c.read(ctx, key, current, func(context.Context) (int, error) {
			if key == "private2" {
				return 0, context.DeadlineExceeded
			}
			return 9, nil
		})
	}
	get("private")
	get("private")
	get("private2")
	c.entries.Close()
	<-c.entries.Done()
	for _, s := range []string{"hit", "miss", "loaded", "failed"} {
		if !strings.Contains(buf.String(), s) {
			t.Errorf("missing %q in %s", s, buf.String())
		}
	}
	if strings.Contains(buf.String(), "private") || strings.Contains(buf.String(), "deadline") {
		t.Fatal("key or error in log")
	}
}
