package creditcard

import (
	"strings"
	"time"
)

type dateVerdict uint8

const (
	dateMalformed dateVerdict = iota
	dateExpired
	dateValid
)

// ValidExpirationDate reports whether value is a well-formed and unexpired
// date in format, using the PHP CardExpirationDate rule's format tokens.
func ValidExpirationDate(value, format string, now time.Time) bool {
	return validateDate(value, format, now) == dateValid
}

type datePart struct {
	value int
	set   bool
}

// Reading the same component twice must produce the same value to round-trip.
func (p *datePart) assign(value int) bool {
	if p.set {
		return p.value == value
	}
	p.value, p.set = value, true
	return true
}

func validateDate(value, format string, now time.Time) dateVerdict {
	year := datePart{value: 1970}
	month := datePart{value: 1}
	day := datePart{value: 1}
	var hour, minute, second datePart
	hasToken := false
	for i := 0; i < len(format); i++ {
		token := format[i]
		var part *datePart
		switch token {
		case 'Y', 'y':
			part = &year
		case 'm', 'n', 'M', 'F':
			part = &month
		case 'd', 'j':
			part = &day
		case 'H':
			part = &hour
		case 'i':
			part = &minute
		case 's':
			part = &second
		}
		if part != nil {
			number, used := readDateToken(value, token)
			if used == 0 || !part.assign(number) {
				return dateMalformed
			}
			value = value[used:]
			hasToken = true
			continue
		}
		if token == '\\' {
			i++
			if i == len(format) {
				return dateMalformed
			}
			token = format[i]
		} else if strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!|+#?;", rune(token)) {
			return dateMalformed
		}
		if strings.ContainsRune("\x00\f\v\n", rune(token)) || len(value) == 0 || value[0] != token {
			return dateMalformed
		}
		value = value[1:]
	}
	y, m, d := year.value, month.value, day.value
	if !hasToken || len(value) != 0 || m < 1 || m > 12 || d < 1 ||
		hour.value > 23 || minute.value > 59 || second.value > 59 ||
		time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC).Day() != d {
		return dateMalformed
	}
	if !currentExpiration(y, m, now) {
		return dateExpired
	}
	return dateValid
}

func readDateToken(value string, token byte) (int, int) {
	if token == 'M' || token == 'F' {
		return readMonthName(value, token)
	}
	width := 2
	if token == 'Y' {
		width = 4
	}
	number, used := readDateDigits(value, width)
	if used == 0 || !canonicalWidth(token, used, width, number) {
		return 0, 0
	}
	if token == 'y' {
		if number < 70 {
			number += 2000
		} else {
			number += 1900
		}
	}
	return number, used
}

func readDateDigits(value string, width int) (number, used int) {
	for used < min(width, len(value)) && isDigit(value[used]) {
		number = number*10 + int(value[used]-'0')
		used++
	}
	return number, used
}

func canonicalWidth(token byte, used, width, number int) bool {
	if token == 'n' || token == 'j' {
		return number >= 10 || used == 1
	}
	return used == width
}

func readMonthName(value string, token byte) (month, used int) {
	for m := time.January; m <= time.December; m++ {
		name := m.String()
		if token == 'M' {
			name = name[:3]
		}
		if strings.HasPrefix(value, name) {
			return int(m), len(name)
		}
	}
	return 0, 0
}
