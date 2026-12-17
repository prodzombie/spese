// Package dashboard assembles read-only views from cached Firefly resources.
package dashboard

import (
	"context"
	"time"

	"github.com/prodzombie/shored"

	"spese/internal/finance"
)

type Source interface {
	Transactions(context.Context, time.Time) ([]finance.Transaction, error)
	Accounts(context.Context, time.Time) ([]finance.Account, error)
	Categories(context.Context) (map[string]string, error)
}

type Reader struct {
	source       Source
	transactions *cache[[]finance.Transaction]
	accounts     *cache[[]finance.Account]
	categories   *cache[map[string]string]
}

func New(source Source, clock shored.Clock) *Reader {
	return &Reader{source: source,
		transactions: newCache[[]finance.Transaction](clock),
		accounts:     newCache[[]finance.Account](clock),
		categories:   newCache[map[string]string](clock),
	}
}

type dataset struct {
	months     []finance.Month
	categories map[string]string
	updatedAt  time.Time
	stale      bool
}

func (r *Reader) read(ctx context.Context, end time.Time, count int, balances, refresh bool) (dataset, error) {
	var d dataset
	if refresh {
		r.categories.expire(ctx, "categories")
	}
	names, err := r.categories.read(ctx, "categories", labels, r.source.Categories)
	if err != nil {
		return dataset{}, err
	}
	d.categories = names.value
	d.stale = names.stale
	start := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, end.Location())
	for i := 1 - count; i <= 0; i++ {
		first := start.AddDate(0, i, 0)
		through := first.AddDate(0, 1, -1)
		if i == 0 {
			through = end
		}
		m, at, stale, err := r.month(ctx, first, through, balances, refresh)
		if err != nil {
			return dataset{}, err
		}
		d.months = append(d.months, m)
		d.updatedAt = at
		d.stale = d.stale || stale
	}
	return d, nil
}

func (r *Reader) month(ctx context.Context, first, through time.Time, balances, refresh bool) (finance.Month, time.Time, bool, error) {
	m := finance.Month{Through: through}
	p := historical
	if first.Format("2006-01") == r.transactions.now().In(first.Location()).Format("2006-01") {
		p = current
	}
	key := first.Format("2006-01")
	if refresh {
		r.transactions.expire(ctx, key)
	}
	tx, err := r.transactions.read(ctx, key, p, func(ctx context.Context) ([]finance.Transaction, error) {
		return r.source.Transactions(ctx, first)
	})
	if err != nil {
		return m, time.Time{}, false, err
	}
	cutoff := through.Format(time.DateOnly)
	for _, row := range tx.value {
		if row.Date <= cutoff {
			m.Rows = append(m.Rows, row)
		}
	}
	if !balances {
		return m, tx.at, tx.stale, nil
	}
	key = through.Format(time.DateOnly)
	if refresh {
		r.accounts.expire(ctx, key)
	}
	accounts, err := r.accounts.read(ctx, key, p, func(ctx context.Context) ([]finance.Account, error) {
		return r.source.Accounts(ctx, through)
	})
	m.Accounts = accounts.value
	at := tx.at
	if accounts.at.Before(at) {
		at = accounts.at
	}
	return m, at, tx.stale || accounts.stale, err
}
