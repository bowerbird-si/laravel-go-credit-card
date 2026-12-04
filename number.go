package creditcard

import (
	"fmt"
	"slices"
	"strings"
)

// Error is a redacted validation category corresponding to a PHP card exception.
type Error string

// Error returns a fixed category, for example "creditcard: length".
func (e Error) Error() string { return "creditcard: " + string(e) }

const (
	// ErrCardNotFound corresponds to PHP's card-not-found exception.
	ErrCardNotFound Error = "card_not_found"
	// ErrInvalidType indicates that PHP's string-or-integer contract was not met.
	ErrInvalidType Error = "invalid_type"
	// ErrEmpty corresponds to PHP's empty-card exception.
	ErrEmpty Error = "empty"
	// ErrCharacters corresponds to PHP's card-characters exception.
	ErrCharacters Error = "characters"
	// ErrLength corresponds to PHP's card-length exception.
	ErrLength Error = "length"
	// ErrChecksum corresponds to PHP's card-checksum exception.
	ErrChecksum Error = "checksum"
	// ErrPattern corresponds to PHP's card-pattern exception.
	ErrPattern Error = "pattern"
	// ErrFunding indicates an invalid PHP card product type.
	ErrFunding Error = "type"
	// ErrName indicates a missing PHP card name.
	ErrName Error = "name"
	// ErrCVCConfig indicates invalid PHP card CVC lengths.
	ErrCVCConfig Error = "cvc_config"
)

// Card is an immutable validation result, corresponding to a PHP card model.
// It holds the brand and number length.
type Card struct {
	brand  Brand
	length int
}

// Brand returns the card's brand, for example the PHP Visa model.
func (c Card) Brand() Brand { return c.brand }

// String describes a PHP card model with only its brand and digit count.
func (c Card) String() string {
	if c.brand.spec == nil {
		return "unvalidated card"
	}
	return fmt.Sprintf("%s card, %d digits", c.brand, c.length)
}

// GoString renders the same redacted description as String under %#v.
func (c Card) GoString() string { return c.String() }

// Parse detects the brand and validates a card number, like PHP's
// Factory::makeFromNumber. For example, Parse("4111 1111 1111 1111") returns a Visa.
func Parse(value any) (Card, error) {
	pan, err := readPAN(value)
	if err != nil {
		return Card{}, err
	}
	brand := detect(pan)
	if brand.spec == nil {
		return Card{}, ErrCardNotFound
	}
	return brand.validate(pan, false)
}

// Detect recognizes the PHP card brand from a number's prefix. For example,
// Detect("411100") recognizes Visa before its length and checksum are checked.
func Detect(value any) (Brand, bool) {
	pan, err := readPAN(value)
	if err != nil || pan.firstInvalid != 0 {
		return Brand{}, false
	}
	brand := detect(pan)
	return brand, brand.spec != nil
}

type cardDigits struct {
	digits       [19]byte
	length       int
	firstInvalid int
	source       string
}

func readPAN(value any) (cardDigits, error) {
	text, ok := decimalText(value)
	if !ok {
		return cardDigits{}, ErrInvalidType
	}
	pan := cardDigits{source: text}
	for i := 0; i < len(text); i++ {
		if panSpace(text[i]) {
			continue
		}
		if pan.length < len(pan.digits) {
			pan.digits[pan.length] = text[i]
		}
		pan.length++
		if pan.firstInvalid == 0 && !isDigit(text[i]) {
			pan.firstInvalid = pan.length
		}
	}
	return pan, nil
}

func (b Brand) validate(pan cardDigits, named bool) (Card, error) {
	if named && pan.length == 0 {
		return Card{}, ErrEmpty
	}
	if pan.firstInvalid != 0 {
		return Card{}, ErrCharacters
	}
	if !slices.Contains(b.spec.lengths, pan.length) {
		return Card{}, ErrLength
	}
	if b.spec.checksum == Luhn {
		digits := pan.normalized()
		if !validLuhn(digits) {
			return Card{}, ErrChecksum
		}
		pan.source = digits
	}
	if named && !b.spec.match(pan) {
		return Card{}, ErrPattern
	}
	return Card{brand: b, length: pan.length}, nil
}

func panSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

func (pan cardDigits) normalized() string {
	if pan.length <= len(pan.digits) {
		return string(pan.digits[:pan.length])
	}
	if len(pan.source) == pan.length {
		return pan.source
	}
	var digits strings.Builder
	digits.Grow(pan.length)
	for i := 0; i < len(pan.source); i++ {
		if !panSpace(pan.source[i]) {
			digits.WriteByte(pan.source[i])
		}
	}
	return digits.String()
}

func validLuhn(digits string) bool {
	sum := 0
	for i := 0; i < len(digits); i++ {
		n := int(digits[i] - '0')
		if (len(digits)-i)%2 == 0 {
			n *= 2
			if n >= 10 {
				n -= 9
			}
		}
		sum = (sum + n) % 10
	}
	return sum == 0
}
