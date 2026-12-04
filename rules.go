package creditcard

import (
	"cmp"
	"context"
	"reflect"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/validation"
)

const (
	// KeyCardInvalid is PHP's MSG_CARD_INVALID key.
	KeyCardInvalid = "validation.credit_card.card_invalid"
	// KeyPatternInvalid is PHP's unused MSG_CARD_PATTER_INVALID key.
	KeyPatternInvalid = "validation.credit_card.card_pattern_invalid"
	// KeyLengthInvalid is PHP's MSG_CARD_LENGTH_INVALID key.
	KeyLengthInvalid = "validation.credit_card.card_length_invalid"
	// KeyChecksumInvalid is PHP's MSG_CARD_CHECKSUM_INVALID key.
	KeyChecksumInvalid = "validation.credit_card.card_checksum_invalid"
	// KeyCVCInvalid is PHP's MSG_CARD_CVC_INVALID key.
	KeyCVCInvalid = "validation.credit_card.card_cvc_invalid"
	// KeyExpirationYearInvalid is PHP's MSG_CARD_EXPIRATION_YEAR_INVALID key.
	KeyExpirationYearInvalid = "validation.credit_card.card_expiration_year_invalid"
	// KeyExpirationMonthInvalid is PHP's MSG_CARD_EXPIRATION_MONTH_INVALID key.
	KeyExpirationMonthInvalid = "validation.credit_card.card_expiration_month_invalid"
	// KeyExpirationDateInvalid is PHP's MSG_CARD_EXPIRATION_DATE_INVALID key.
	KeyExpirationDateInvalid = "validation.credit_card.card_expiration_date_invalid"
	// KeyExpirationDateFormatInvalid is PHP's MSG_CARD_EXPIRATION_DATE_FORMAT_INVALID key.
	KeyExpirationDateFormatInvalid = "validation.credit_card.card_expiration_date_format_invalid"
)

var defaultMessages = map[string]string{
	KeyCardInvalid:                 "The :attribute is not a valid card number.",
	KeyLengthInvalid:               "The :attribute is not a valid card number length.",
	KeyChecksumInvalid:             "The :attribute is not a valid card number (checksum).",
	KeyCVCInvalid:                  "The :attribute is not a valid security code.",
	KeyExpirationYearInvalid:       "The :attribute is not a valid expiration year.",
	KeyExpirationMonthInvalid:      "The :attribute is not a valid expiration month.",
	KeyExpirationDateInvalid:       "The :attribute is not a valid expiration date.",
	KeyExpirationDateFormatInvalid: "The :attribute is not a valid date.",
}

// Rule is a Laravel for Go validator corresponding to a PHP card rule.
// Use constructors like Number() and ExpirationDate("m/y").
type Rule struct {
	name     string
	check    func(context.Context, validation.Field) string
	message  string
	messages map[string]string
}

// Message returns a rule with one message for every failure, analogous to
// replacing the PHP rule's translation text.
func (r Rule) Message(text string) Rule {
	r.message = text
	return r
}

// MessageFor returns a rule with a message for one PHP translation key.
// For example, Number().MessageFor(KeyLengthInvalid, "Check the number of digits.").
func (r Rule) MessageFor(key, text string) Rule {
	messages := make(map[string]string, len(r.messages)+1)
	for existing, message := range r.messages {
		messages[existing] = message
	}
	messages[key] = text
	r.messages = messages
	return r
}

// Validate checks a Laravel field and returns a failure for the corresponding
// PHP message category. Expiration rules expect a Laravel application context.
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	if r.check == nil {
		return &validation.Failure{Rule: "credit_card", Message: "The card validation rule is not configured."}
	}
	key := r.check(ctx, field)
	if key == "" {
		return nil
	}
	return &validation.Failure{Rule: r.name, Message: cmp.Or(r.message, r.messages[key], defaultMessages[key])}
}

func failedUnless(ok bool, key string) string {
	if ok {
		return ""
	}
	return key
}

// Number implements the PHP CardNumber rule as a Laravel for Go rule.
func Number() Rule {
	return Rule{name: "card_number", check: func(_ context.Context, field validation.Field) string {
		_, err := Parse(field.Value)
		switch err {
		case nil:
			return ""
		case ErrLength:
			return KeyLengthInvalid
		case ErrChecksum:
			return KeyChecksumInvalid
		default:
			return KeyCardInvalid
		}
	}}
}

// CVC implements PHP CardCvc using the sibling card_number field.
func CVC() Rule { return CVCFrom("card_number") }

// CVCFrom implements PHP CardCvc using a relative field path such as "number".
func CVCFrom(path string) Rule {
	return Rule{name: "card_cvc", check: func(_ context.Context, field validation.Field) string {
		return failedUnless(ValidCVCFor(field.Other(path).Value, field.Value), KeyCVCInvalid)
	}}
}

// CVCFor implements PHP CardCvc with an explicit number. Only its validated
// brand is retained.
func CVCFor(number any) Rule {
	card, _ := Parse(number)
	brand := card.Brand()
	return Rule{name: "card_cvc", check: func(_ context.Context, field validation.Field) string {
		return failedUnless(brand.ValidCVC(field.Value), KeyCVCInvalid)
	}}
}

// ExpirationYear implements PHP CardExpirationYear with the sibling expiration_month field.
func ExpirationYear() Rule { return ExpirationYearFrom("expiration_month") }

// ExpirationYearFrom implements PHP CardExpirationYear with a relative field path such as "month".
func ExpirationYearFrom(path string) Rule {
	return expirationYear(func(field validation.Field) any { return field.Other(path).Value })
}

// ExpirationYearFor implements PHP CardExpirationYear with an explicit month, such as 12.
func ExpirationYearFor(month any) Rule {
	m, _ := readMonth(month)
	return expirationYear(func(validation.Field) any { return m })
}

func expirationYear(month func(validation.Field) any) Rule {
	return Rule{name: "card_expiration_year", check: func(ctx context.Context, field validation.Field) string {
		return failedUnless(validateExpiration(field.Value, month(field), date.Now(ctx)), KeyExpirationYearInvalid)
	}}
}

// ExpirationMonth implements PHP CardExpirationMonth with the sibling expiration_year field.
func ExpirationMonth() Rule { return ExpirationMonthFrom("expiration_year") }

// ExpirationMonthFrom implements PHP CardExpirationMonth with a relative field path such as "year".
func ExpirationMonthFrom(path string) Rule {
	return expirationMonth(func(field validation.Field) any { return field.Other(path).Value })
}

// ExpirationMonthFor implements PHP CardExpirationMonth with an explicit year, such as "28".
func ExpirationMonthFor(year any) Rule {
	text, ok := expirationYearText(year)
	if !ok {
		text = ""
	}
	text = strings.Clone(text)
	return expirationMonth(func(validation.Field) any { return text })
}

func expirationMonth(year func(validation.Field) any) Rule {
	return Rule{name: "card_expiration_month", check: func(ctx context.Context, field validation.Field) string {
		return failedUnless(validateExpiration(year(field), field.Value, date.Now(ctx)), KeyExpirationMonthInvalid)
	}}
}

// ExpirationDate implements PHP CardExpirationDate using a PHP format such as "m/y".
func ExpirationDate(phpFormat string) Rule {
	return Rule{name: "card_expiration_date", check: func(ctx context.Context, field validation.Field) string {
		value := reflect.ValueOf(field.Value)
		if value.Kind() != reflect.String {
			return KeyExpirationDateFormatInvalid
		}
		switch validateDate(value.String(), phpFormat, date.Now(ctx)) {
		case dateValid:
			return ""
		case dateExpired:
			return KeyExpirationDateInvalid
		default:
			return KeyExpirationDateFormatInvalid
		}
	}}
}
