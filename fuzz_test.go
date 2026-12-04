package creditcard

import (
	"strings"
	"testing"
	"time"
)

func FuzzPAN(f *testing.F) {
	for _, seed := range []string{"4111 0000 0000 0008", "4111000000000009", "", "\x00", "４１１１", strings.Repeat("9", 64)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		_, err := Parse(value)
		if err != nil {
			assertRedacted(t, value, err.Error())
		}
		visa, _ := BrandNamed("visa")
		_, err = visa.Parse(value)
		if err != nil {
			assertRedacted(t, value, err.Error())
		}
		Detect(value)
	})
}

func FuzzCVC(f *testing.F) {
	for _, seed := range []string{"012", "1234", "12345", "012\n", "\x00", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		valid := ValidCVC(value)
		if valid && (len(value) != 3 && len(value) != 4 || strings.Trim(value, "0123456789") != "") {
			t.Fatal("accepted malformed CVC")
		}
	})
}

func FuzzExpirationYear(f *testing.F) {
	for _, seed := range []string{"2026", " 26\t", "\x002026", strings.Repeat("9", 64)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		year, valid := readYear(value, 2026)
		if valid && (year < 2000 || year > 2099) {
			t.Fatal("year is outside the current century")
		}
	})
}

func FuzzExpirationMonth(f *testing.F) {
	for _, seed := range []string{"12", " 1\t", "\x001", "", "13", "012"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		month, valid := readMonth(value)
		if valid && (month < 1 || month > 12) {
			t.Fatal("month is out of bounds")
		}
	})
}

func FuzzExpirationDate(f *testing.F) {
	f.Add("12/26", "m/y")
	f.Add("2027-02-29", "Y-m-d")
	f.Add("Jan 30", "M y")
	f.Add("\x00", "Y")
	f.Add("2027", "Y\\")
	f.Add(strings.Repeat("9", 64), "Y")
	f.Fuzz(func(t *testing.T, value, format string) {
		now := time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC)
		ValidExpirationDate(value, format, now)
	})
}

func assertRedacted(t *testing.T, value, message string) {
	t.Helper()
	for i := 0; i+4 <= len(value); i++ {
		run := value[i : i+4]
		if strings.Trim(run, "0123456789") == "" && strings.Contains(message, run) {
			t.Fatal("error contains submitted digits")
		}
	}
}
