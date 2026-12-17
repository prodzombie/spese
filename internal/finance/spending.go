package finance

import (
	"cmp"
	"maps"
	"slices"
)

type Total struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Cents int64  `json:"cents"`
	Count int    `json:"count"`
}

type Category struct {
	Total
	TypicalCents *int64   `json:"typicalCents"`
	History      []*int64 `json:"history"`
}

func CategoryName(names map[string]string, id string) string {
	if id == "" {
		return "Senza categoria"
	}
	if name := names[id]; name != "" {
		return name
	}
	return "Categoria " + id
}

func byAmount(a, b Total) int {
	return cmp.Or(cmp.Compare(b.Cents, a.Cents), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
}

func Categories(months []Month, names map[string]string) []Category {
	last := len(months) - 1
	cutoff := months[last].comparisonDay()
	totals := map[string]*Category{}
	comparison := map[string][3]int64{}
	for i, m := range months {
		for _, r := range m.Rows {
			if !r.expense() {
				continue
			}
			id := r.CategoryID
			c := totals[id]
			if c == nil {
				c = &Category{Total: Total{ID: id, Name: CategoryName(names, id)}, History: make([]*int64, len(months))}
				totals[id] = c
			}
			if c.History[i] == nil {
				c.History[i] = new(int64)
			}
			*c.History[i] += r.Cents
			if i == last {
				c.Cents += r.Cents
				c.Count++
			} else if i >= last-3 && r.day() <= cutoff {
				past := comparison[id]
				past[i-last+3] += r.Cents
				comparison[id] = past
			}
		}
	}
	compare := comparisonHistory(months) != nil
	result := make([]Category, 0, len(totals))
	for id, c := range totals {
		for i, v := range c.History {
			if v == nil && len(months[i].Rows) > 0 {
				c.History[i] = new(int64)
			}
		}
		if compare {
			typical := median(comparison[id])
			c.TypicalCents = &typical
		}
		result = append(result, *c)
	}
	slices.SortFunc(result, func(a, b Category) int { return byAmount(a.Total, b.Total) })
	return result
}

func (m Month) Merchants() []Total {
	totals := map[string]Total{}
	for _, r := range m.Rows {
		if !r.expense() {
			continue
		}
		v := totals[r.DestinationID]
		v.ID, v.Name = r.DestinationID, r.Destination
		v.Cents += r.Cents
		v.Count++
		totals[v.ID] = v
	}
	return slices.SortedFunc(maps.Values(totals), byAmount)
}
