package firefly

import "testing"

func TestCents(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		want    int64
		invalid bool
	}{
		{"0", 0, false}, {"10.10", 1010, false}, {"-0.09", -9, false}, {"3.4", 340, false},
		{"17.290000000000", 1729, false}, {"90071992547409.91", 9007199254740991, false},
		{"1.001", 0, true}, {"", 0, true}, {"1,20", 0, true}, {"5e2", 0, true}, {"1.2.3", 0, true},
		{"123456789012345678901", 0, true},
	} {
		got, err := cents(tc.raw)
		if (err != nil) != tc.invalid || got != tc.want {
			t.Errorf("cents(%q) = %d, %v", tc.raw, got, err)
		}
	}
}
