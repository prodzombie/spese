package finance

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
