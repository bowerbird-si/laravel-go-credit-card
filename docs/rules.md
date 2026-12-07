# Validation rules

Attach typed card number, CVC and expiration rules to Laravel for Go forms, customize failure messages by key and keep sensitive fields out of sessions.

## Attach rules to a form

Define `Rules() validation.Rules` on your form struct (or pass `rule.Field` calls directly to `validation.Validate`). Keep card numbers and CVCs in `string` fields so leading zeroes are never dropped:

```go
package main

import (
	"github.com/bowerbird-si/laravel-go-credit-card"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type CheckoutForm struct {
	CardNumber string `json:"card_number"`
	CVC        string `json:"cvc"`
	Expiry     string `json:"expiry"`
}

func (f *CheckoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CardNumber, rule.Required, creditcard.Number()),
		rule.Field(&f.CVC, rule.Required, creditcard.CVC()),
		rule.Field(&f.Expiry, rule.Required, creditcard.ExpirationDate("m/y")),
	)
}
```

Laravel skips card rules on omitted, `nil` and blank fields, so pair every mandatory input with `rule.Required`.

## Rule constructors

| Constructor | Behaviour |
| --- | --- |
| `creditcard.Number()` | Detects the built-in brand in priority order and checks characters, allowed length and Luhn checksum (skipping Luhn for UnionPay) |
| `creditcard.CVC()` | Checks the CVC length against the sibling `card_number` field |
| `creditcard.CVCFrom(path)` | Checks the CVC length against another relative field path (such as `"number"`) |
| `creditcard.CVCFor(number)` | Checks the CVC length against an already-known card number (only the validated brand is retained) |
| `creditcard.ExpirationDate(phpFormat)` | Checks a formatted expiration date string (such as `"m/y"` or `"m/Y"`) against the Laravel application clock |
| `creditcard.ExpirationYear()` | Checks the expiration year against the sibling `expiration_month` field |
| `creditcard.ExpirationYearFrom(path)` | Checks the expiration year against another relative month field path |
| `creditcard.ExpirationYearFor(month)` | Checks the expiration year against an explicit month (such as `12`) |
| `creditcard.ExpirationMonth()` | Checks the expiration month against the sibling `expiration_year` field |
| `creditcard.ExpirationMonthFrom(path)` | Checks the expiration month against another relative year field path |
| `creditcard.ExpirationMonthFor(year)` | Checks the expiration month against an explicit year (such as `"28"` or `2028`) |

All three expiration rules read the Laravel application clock from `ctx` (`date.Now(ctx)`), so they require a Laravel application context and automatically respect frozen test clocks. A card remains valid through the end of its expiration month. Split year/month fields expand two-digit years in the current century, while `ExpirationDate` applies PHP's `00`–`69` → `2000`–`2069` and `70`–`99` → `1970`–`1999` pivot.

## Customize failure messages

Every `Rule` returns an immutable copy from `.Message(text)` (overrides every failure key on that rule) and `.MessageFor(key, text)` (overrides a single PHP translation key). Laravel fills `:attribute` with the field name or label:

```go
numberRule := creditcard.Number().
	MessageFor(creditcard.KeyLengthInvalid, "Check the number of digits in :attribute.").
	MessageFor(creditcard.KeyChecksumInvalid, "Check the digits of :attribute for typos.")

expiryRule := creditcard.ExpirationDate("m/y").
	MessageFor(creditcard.KeyExpirationDateFormatInvalid, "Enter :attribute as MM/YY.").
	MessageFor(creditcard.KeyExpirationDateInvalid, "This card has expired.")

cvcRule := creditcard.CVCFrom("number").Message("Enter a valid security code.")
```

| Constant | Default English message |
| --- | --- |
| `KeyCardInvalid` | `The :attribute is not a valid card number.` |
| `KeyLengthInvalid` | `The :attribute is not a valid card number length.` |
| `KeyChecksumInvalid` | `The :attribute is not a valid card number (checksum).` |
| `KeyCVCInvalid` | `The :attribute is not a valid security code.` |
| `KeyExpirationYearInvalid` | `The :attribute is not a valid expiration year.` |
| `KeyExpirationMonthInvalid` | `The :attribute is not a valid expiration month.` |
| `KeyExpirationDateInvalid` | `The :attribute is not a valid expiration date.` |
| `KeyExpirationDateFormatInvalid` | `The :attribute is not a valid date.` |

`KeyPatternInvalid` is also exported for PHP parity (`validation.credit_card.card_pattern_invalid`) and is not emitted by `Number()`.

## Browser forms and `DontFlash`

Submit card numbers and CVCs in the body of a `POST` request—never in URL query parameters, which Laravel may store in the session as a redirect target.

Configure `Errors.DontFlash` on `laravel.Options` so validation redirects and `web.Back().WithInput()` never flash PANs or CVCs to the session:

```go
opts := laravel.Options{
	Errors: web.Errors{
		DontFlash: []string{"card_number", "cvc", "cards.*.number", "cards.*.cvc"},
	},
}
```

Card rules discard the PAN and CVC after checking syntax, length and checksum and omit them from all errors and diagnostics. Use your payment service provider to authorize accounts and verify security codes with the issuer.

## Next steps

- Review built-in brands, custom `BrandSpec` and direct Go helpers in [Brands and direct API](brands-and-specs.md).
- Copy tested checkout and nested-form recipes from the [Cookbook](cookbook.md).
- Look up error constants and common pitfalls in [Troubleshooting](troubleshooting.md).
