package firefly

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var amount = regexp.MustCompile(`^(-?[0-9]+)(?:\.([0-9]{1,2})0*)?$`)

// Firefly serializes decimal strings, sometimes padded to the database scale.
func cents(raw string) (int64, error) {
	parts := amount.FindStringSubmatch(raw)
	if parts != nil {
		value, err := strconv.ParseInt(parts[1]+parts[2]+strings.Repeat("0", 2-len(parts[2])), 10, 64)
		if err == nil {
			return value, nil
		}
	}
	return 0, errors.New("invalid euro amount")
}

// Preserve the currency so the dashboard can report exclusions without guessing rates.
func euroAmount(currency, raw string) (int64, error) {
	if currency != "EUR" {
		return 0, nil
	}
	return cents(raw)
}
