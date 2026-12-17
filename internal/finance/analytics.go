package finance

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
