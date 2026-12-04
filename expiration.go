package creditcard

import (
	"strings"
	"time"
)

// ValidExpiration reports whether a year and month are current or in the future
// as of now. It corresponds to PHP's CardExpirationDateValidator::validate.
func ValidExpiration(year, month any, now time.Time) bool {
	return validateExpiration(year, month, now)
}

func validateExpiration(year, month any, now time.Time) bool {
	y, ok := readYear(year, now.Year())
	if !ok {
		return false
	}
	m, ok := readMonth(month)
	return ok && currentExpiration(y, m, now)
}

func readYear(value any, currentYear int) (int, bool) {
	s, ok := expirationYearText(value)
	if !ok {
		return 0, false
	}
	year, ok := decimalDigits(s)
	if len(s) == 2 {
		year += currentYear / 100 * 100
	}
	return year, ok && year/100 == currentYear/100
}

func expirationYearText(value any) (string, bool) {
	s, ok := decimalText(value)
	s = strings.Trim(s, " \t\n\r\v")
	return s, ok && (len(s) == 2 || len(s) == 4)
}

func readMonth(value any) (int, bool) {
	s, ok := decimalText(value)
	if !ok {
		return 0, false
	}
	s = strings.Trim(s, " \t\n\r\v")
	if len(s) > 2 {
		return 0, false
	}
	month, ok := decimalDigits(s)
	return month, ok && month >= 1 && month <= 12
}

func currentExpiration(year, month int, now time.Time) bool {
	return year/100 == now.Year()/100 &&
		(year > now.Year() || year == now.Year() && month >= int(now.Month()))
}
