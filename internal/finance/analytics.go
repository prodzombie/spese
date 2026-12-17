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
	ExcludedCents  int64  `json:"excludedCents,omitempty"`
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

func comparisonHistory(months []Month) []Month {
	if len(months) < 4 {
		return nil
	}
	history := months[len(months)-4 : len(months)-1]
	for _, m := range history {
		f := m.Flow()
		if f.IncomeCents == 0 && f.ExpenseCents == 0 {
			return nil
		}
	}
	return history
}

// Forecast uses only money already received. Filter each remainder before
// taking its median, keeping the historical totals and today's savings intact.
func Forecast(months []Month) *Estimate {
	history := comparisonHistory(months)
	if history == nil {
		return nil
	}
	today := months[len(months)-1]
	day := today.comparisonDay()
	threshold := outlierThreshold(history)
	var e Estimate
	var before, projected, full [3]int64
	for i, m := range history {
		for _, row := range m.Rows {
			if !row.expense() {
				continue
			}
			full[i] += row.Cents
			if row.day() <= day {
				before[i] += row.Cents
			} else if row.Cents <= threshold || row.recurs(history, i) {
				projected[i] += row.Cents
			}
		}
		remaining := full[i] - before[i]
		e.Samples[i] = Sample{
			Month: m.Through.Format("2006-01"), ToDateCents: before[i],
			RemainingCents: remaining, ExcludedCents: remaining - projected[i],
		}
	}
	e.ToDateCents = median(before)
	e.RemainingCents = median(projected)
	e.TypicalCents = median(full)
	e.MarginCents = today.Flow().SavingsCents - e.RemainingCents
	return &e
}

type Point struct {
	Day          int    `json:"day"`
	SpentCents   *int64 `json:"spentCents"`
	TypicalCents *int64 `json:"typicalCents"`
}

func cumulative(m Month) [32]int64 {
	var sums [32]int64
	for _, row := range m.Rows {
		if row.expense() {
			sums[row.day()] += row.Cents
		}
	}
	for i := 1; i < len(sums); i++ {
		sums[i] += sums[i-1]
	}
	return sums
}

func Daily(months []Month) []Point {
	m := months[len(months)-1]
	days := m.Through.AddDate(0, 1, -m.Through.Day()).Day()
	points := make([]Point, days)
	actual := cumulative(m)
	history := comparisonHistory(months)
	var past [3][32]int64
	for i, month := range history {
		past[i] = cumulative(month)
	}
	for i := range points {
		day := i + 1
		points[i].Day = day
		if day <= m.Through.Day() {
			points[i].SpentCents = &actual[day]
		}
		if history != nil {
			if day == days {
				day = 31
			}
			typical := median([3]int64{past[0][day], past[1][day], past[2][day]})
			points[i].TypicalCents = &typical
		}
	}
	return points
}

type Balance struct {
	AsOf             string    `json:"asOf"`
	AssetsCents      int64     `json:"assetsCents"`
	LiabilitiesCents int64     `json:"liabilitiesCents"`
	NetCents         int64     `json:"netCents"`
	Accounts         []Account `json:"accounts"`
}

func (m Month) Balance() *Balance {
	b := Balance{AsOf: m.Through.Format("2006-01-02")}
	for _, a := range m.Accounts {
		if a.Currency != "EUR" {
			continue
		}
		b.Accounts = append(b.Accounts, a)
		if a.Liability {
			b.LiabilitiesCents += a.Cents
		} else {
			b.AssetsCents += a.Cents
		}
	}
	if len(b.Accounts) == 0 {
		return nil
	}
	b.NetCents = b.AssetsCents + b.LiabilitiesCents
	return &b
}
