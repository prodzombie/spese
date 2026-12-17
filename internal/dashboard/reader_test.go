package dashboard

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prodzombie/shored/fakeclock"

	"spese/internal/finance"
)

type stubSource struct {
	transactions, accounts, categories atomic.Int32
}

func (s *stubSource) Transactions(_ context.Context, m time.Time) ([]finance.Transaction, error) {
	s.transactions.Add(1)
	return []finance.Transaction{{ID: m.Format("2006-01"), Date: m.Format(time.DateOnly), CategoryID: "12"}}, nil
}

func (s *stubSource) Accounts(_ context.Context, date time.Time) ([]finance.Account, error) {
	s.accounts.Add(1)
	return []finance.Account{{ID: date.Format(time.DateOnly)}}, nil
}

func (s *stubSource) Categories(context.Context) (map[string]string, error) {
	s.categories.Add(1)
	return map[string]string{"12": "Casa"}, nil
}

func TestOverlappingRanges(t *testing.T) {
	start := time.Date(2026, 1, 16, 12, 30, 0, 0, time.UTC)
	clock := fakeclock.New(start)
	source := new(stubSource)
	reader := New(source, clock)
	read := func(n int, balances, refresh bool) dataset {
		d, err := reader.read(t.Context(), start, n, balances, refresh)
		if err != nil || len(d.months) != n || d.categories["12"] != "Casa" || d.stale {
			t.Fatalf("dataset: %+v, %v", d, err)
		}
		return d
	}
	first := read(3, true, false)
	if first.months[0].Rows[0].ID != "2025-11" || first.months[1].Accounts[0].ID != "2025-12-31" || first.months[2].Accounts[0].ID != "2026-01-16" || !first.updatedAt.Equal(start) {
		t.Fatalf("first: %+v", first)
	}
	read(4, false, false)
	check := func(wantTx, wantAcct, wantCat int32) {
		t.Helper()
		if source.transactions.Load() != wantTx || source.accounts.Load() != wantAcct || source.categories.Load() != wantCat {
			t.Fatalf("calls: %d / %d / %d", source.transactions.Load(), source.accounts.Load(), source.categories.Load())
		}
	}
	check(4, 3, 1)
	clock.Advance(6 * time.Minute)
	next := read(3, true, false)
	check(5, 4, 1)
	if !next.updatedAt.Equal(clock.Now()) {
		t.Errorf("last update: %v", next.updatedAt)
	}
	read(3, true, true)
	check(8, 7, 2)
}

type scheduledSource struct{ stubSource }

func (s *scheduledSource) Transactions(_ context.Context, m time.Time) ([]finance.Transaction, error) {
	s.transactions.Add(1)
	return []finance.Transaction{{Date: m.AddDate(0, 0, 20).Format(time.DateOnly)}, {Date: m.Format(time.DateOnly)}}, nil
}

func TestThroughDate(t *testing.T) {
	start := time.Date(2026, 1, 16, 12, 30, 0, 0, time.UTC)
	s := new(scheduledSource)
	reader := New(s, fakeclock.New(start))
	for _, tc := range []struct{ day, count int }{{15, 1}, {5, 1}, {21, 2}} {
		d, err := reader.read(t.Context(), time.Date(2026, 1, tc.day, 0, 0, 0, 0, time.UTC), 1, false, false)
		if err != nil || len(d.months[0].Rows) != tc.count || s.transactions.Load() != 1 {
			t.Fatalf("day %d: %+v, %v", tc.day, d, err)
		}
	}
}

type gatedSource struct {
	stubSource
	started chan struct{}
	release chan struct{}
}

func (s *gatedSource) Transactions(ctx context.Context, _ time.Time) ([]finance.Transaction, error) {
	s.started <- struct{}{}
	select {
	case <-s.release:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestBoundedHistory(t *testing.T) {
	start := time.Now()
	s := &gatedSource{started: make(chan struct{}, 12), release: make(chan struct{})}
	r := New(s, fakeclock.New(start))
	result := make(chan error, 1)
	go func() { _, err := r.read(t.Context(), start, 12, false, false); result <- err }()
	for i := range 4 {
		select {
		case <-s.started:
		case <-time.After(time.Second):
			close(s.release)
			<-result
			t.Fatalf("only %d parallel loads", i)
		}
	}
	select {
	case <-s.started:
		t.Error("more than four months in flight")
	case <-time.After(25 * time.Millisecond):
	}
	close(s.release)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestShutdown(t *testing.T) {
	start := time.Now()
	s := &gatedSource{started: make(chan struct{}, 1), release: make(chan struct{})}
	r := New(s, fakeclock.New(start))
	result := make(chan error, 1)
	go func() { _, err := r.read(t.Context(), start, 1, true, false); result <- err }()
	<-s.started
	r.Close()
	if err := <-result; err == nil {
		t.Error("expected canceled load")
	}
	for _, done := range []<-chan struct{}{r.categories.entries.Done(), r.transactions.entries.Done(), r.accounts.entries.Done()} {
		select {
		case <-done:
		default:
			t.Error("still running")
		}
	}
}

func BenchmarkRead(b *testing.B) {
	for _, tc := range []struct {
		name    string
		refresh bool
	}{{"cold", true}, {"warm", false}} {
		b.Run(tc.name, func(b *testing.B) {
			s := new(stubSource)
			reader := New(s, nil)
			defer reader.Close()
			now := time.Now()
			b.ReportAllocs()
			for b.Loop() {
				if _, err := reader.read(b.Context(), now, 1, true, tc.refresh); err != nil {
					b.Fatal(err)
				}
			}
			want := int32(1)
			if tc.refresh {
				want = int32(b.N)
			}
			if s.transactions.Load() != want {
				b.Fatalf("calls=%d, want %d", s.transactions.Load(), want)
			}
		})
	}
}
