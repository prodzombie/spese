package finance

import (
	"slices"
	"strconv"
)

type Flow struct {
	Month        string   `json:"month"`
	IncomeCents  int64    `json:"incomeCents"`
	ExpenseCents int64    `json:"expenseCents"`
	SavingsCents int64    `json:"savingsCents"`
	Rate         *float64 `json:"rate"`
}

func (m Month) Flow() Flow {
	f := Flow{Month: m.Through.Format("2006-01")}
	for _, row := range m.Rows {
		if row.Currency != "EUR" {
			continue
		}
		switch row.Kind {
		case "deposit":
			f.IncomeCents += row.Cents
		case "withdrawal":
			f.ExpenseCents += row.Cents
		}
	}
	f.SavingsCents = f.IncomeCents - f.ExpenseCents
	if f.IncomeCents > 0 {
		rate := float64(f.SavingsCents) * 100 / float64(f.IncomeCents)
		f.Rate = &rate
	}
	return f
}

type Sample struct {
	Month          string `json:"month"`
	ToDateCents    int64  `json:"toDateCents"`
	RemainingCents int64  `json:"remainingCents"`
}

type Estimate struct {
	ToDateCents    int64     `json:"toDateCents"`
	RemainingCents int64     `json:"remainingCents"`
	TypicalCents   int64     `json:"typicalCents"`
	MarginCents    int64     `json:"marginCents"`
	Samples        [3]Sample `json:"samples"`
}

func median(v [3]int64) int64 {
	slices.Sort(v[:])
	return v[1]
}

func (r Transaction) day() int {
	day, _ := strconv.Atoi(r.Date[8:])
	return day
}

func (r Transaction) expense() bool { return r.Kind == "withdrawal" && r.Currency == "EUR" }

func (m Month) comparisonDay() int {
	if m.Through.AddDate(0, 0, 1).Day() == 1 {
		return 31
	}
	return m.Through.Day()
}

// Forecast uses only money already received. The median of the remainders
// avoids subtracting two medians that may describe different months.
func Forecast(months []Month) *Estimate {
	if len(months) < 4 {
		return nil
	}
	window := months[len(months)-4:]
	today := window[3]
	var e Estimate
	var before, after, full [3]int64
	for i, m := range window[:3] {
		f := m.Flow()
		if f.IncomeCents == 0 && f.ExpenseCents == 0 {
			return nil
		}
		full[i] = f.ExpenseCents
		for _, row := range m.Rows {
			if row.expense() && row.day() <= today.comparisonDay() {
				before[i] += row.Cents
			}
		}
		after[i] = full[i] - before[i]
		e.Samples[i] = Sample{Month: f.Month, ToDateCents: before[i], RemainingCents: after[i]}
	}
	e.ToDateCents = median(before)
	e.RemainingCents = median(after)
	e.TypicalCents = median(full)
	e.MarginCents = today.Flow().SavingsCents - e.RemainingCents
	return &e
}
