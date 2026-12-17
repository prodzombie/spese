package finance

import (
	"math"
	"slices"
)

// Use whole months so the threshold stays stable as the current month advances.
func outlierThreshold(history []Month) int64 {
	var amounts []int64
	for _, m := range history {
		for _, row := range m.Rows {
			if row.expense() && row.Cents > 0 {
				amounts = append(amounts, row.Cents)
			}
		}
	}
	n := len(amounts)
	if n < 8 { // Require at least two observations per quarter.
		return math.MaxInt64
	}
	slices.Sort(amounts)
	// Nearest-rank quartiles. Only amounts strictly above Q3 + 1.5 IQR
	// qualify, so rounding the cutoff down to whole cents is exact.
	q1, q3 := amounts[(n-1)/4], amounts[(3*n-1)/4]
	iqr := q3 - q1
	if math.MaxInt64-q3-iqr < iqr/2 {
		return math.MaxInt64
	}
	return q3 + iqr + iqr/2
}

// A large extra payment can go to the same payee as a regular instalment.
// Measure the 20% tolerance against the smaller amount in either direction.
func (r Transaction) recurs(history []Month, month int) bool {
	if r.DestinationID == "" {
		return false
	}
	for i, m := range history {
		if i == month {
			continue
		}
		for _, other := range m.Rows {
			if other.DestinationID != r.DestinationID || !other.expense() || other.Cents <= 0 {
				continue
			}
			lo, hi := min(r.Cents, other.Cents), max(r.Cents, other.Cents)
			if hi-lo <= lo/5 {
				return true
			}
		}
	}
	return false
}
