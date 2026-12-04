package creditcard

import (
	"testing"
	"time"
)

func TestExpiration(t *testing.T) {
	now := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)
	for _, tc := range []struct {
		year, month any
		valid       bool
	}{
		{" 26\t", "1", true}, {2026, 2, true}, {"70", "05", true},
		{"2025", "12", false}, {"2100", "01", false}, {"2026", "13", false},
		{"\x002026", "1", false}, {"2026", "\f1", false},
	} {
		if got := validateExpiration(tc.year, tc.month, now); got != tc.valid {
			t.Errorf("expiration %q/%q: got %t, want %t", tc.year, tc.month, got, tc.valid)
		}
	}
}

func TestFormattedExpiration(t *testing.T) {
	now := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value, format string
		want          dateVerdict
	}{
		{"01/26", "m/y", dateValid}, {"05/70", "m/y", dateExpired},
		{"2028-02-29", "Y-m-d", dateValid}, {"2027-02-29", "Y-m-d", dateMalformed},
		{"Jan 30", "M y", dateValid}, {"01 Feb 2027", "m M Y", dateMalformed}, {"jan 30", "M y", dateMalformed},
		{"12027", "nY", dateMalformed}, {"0026-12", "Y-m", dateExpired},
		{"2027m02", `Y\mm`, dateValid}, {"2027-02\x00", "Y-m", dateMalformed},
		{"2027-02", "Y-m H", dateMalformed},
	} {
		if got := validateDate(tc.value, tc.format, now); got != tc.want {
			t.Errorf("date %q with format %q: got %v, want %v", tc.value, tc.format, got, tc.want)
		}
	}
}
