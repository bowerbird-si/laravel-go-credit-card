# Migrating from PHP

Map calls and rules from laravel-validation-rules/credit-card to Go and Laravel for Go, including custom brands and message keys.

## Side-by-side example

PHP (`laravel-validation-rules/credit-card`):

```php
$request->validate([
    'card_number' => ['required', new CardNumber],
    'cvc' => ['required', new CardCvc($request->input('card_number'))],
    'expiry' => ['required', new CardExpirationDate('m/y')],
]);
```

Go (`laravel-go-credit-card`):

```go
validation.For(f,
	rule.Field(&f.CardNumber, rule.Required, creditcard.Number()),
	rule.Field(&f.CVC, rule.Required, creditcard.CVC()),
	rule.Field(&f.Expiry, rule.Required, creditcard.ExpirationDate("m/y")),
)
```

## PHP to Go mapping

| PHP | Go |
| --- | --- |
| `Factory::makeFromNumber($number)` | `creditcard.Parse(number)` |
| `new Visa($number)` or `setCardNumber($number)` | Look up `creditcard.BrandNamed("visa")`, then call `brand.Parse(number)` |
| `$card->isValidCvc($cvc)` | `card.Brand().ValidCVC(cvc)` or `creditcard.ValidCVCFor(number, cvc)` |
| `Card::isValidCvcLength($cvc, $lengths)` | `creditcard.ValidCVCLength(cvc, lengths...)` |
| `ExpirationDateValidator::validate($year, $month)` | `creditcard.ValidExpiration(year, month, now)` |
| `new CardNumber()` | `creditcard.Number()` |
| `new CardCvc($cardNumber)` | `creditcard.CVC()`, `creditcard.CVCFrom("number")`, or `creditcard.CVCFor(number)` |
| `new CardExpirationYear($month)` | `creditcard.ExpirationYear()` or `creditcard.ExpirationYearFor(month)` |
| `new CardExpirationMonth($year)` | `creditcard.ExpirationMonth()` or `creditcard.ExpirationMonthFor(year)` |
| `new CardExpirationDate('m/y')` | `creditcard.ExpirationDate("m/y")` |
| `Cards\Discovery` | `creditcard.BrandNamed("discover")` |
| `MSG_*` translation keys | `creditcard.Key*` constants with `Message` or `MessageFor` |
| Custom card subclass | `creditcard.NewBrand(creditcard.BrandSpec{...})` |

## Form rules and messages

- Add `rule.Required` to mandatory fields. Laravel for Go skips card rules on missing, null, and blank values.
- Configure [`web.Errors.DontFlash`](getting-started.md#keep-card-fields-out-of-old-input) for every card number and CVC field (including nested paths) before accepting browser form submissions so failed redirects do not flash card data into the session.
- Go rule messages default to English text rather than PHP translation keys. Pass `creditcard.Message` or `creditcard.MessageFor` with an exported `creditcard.Key*` constant when your application renders localized keys.

## Input and behavior differences

- **Immutable, redacted cards:** `creditcard.Parse` returns a `Card` holding only brand metadata and digit count. Errors, messages, and `String()` output never repeat the submitted PAN or CVC.
- **Explicit whitespace and types:** Parsing strips ASCII whitespace (` `, `\t`, `\n`, `\r`, `\v`, `\f`) before brand detection. Direct helpers accept Go strings and integer types, while floats and `[]byte` fail with `ErrInvalidType` (prefer strings so leading zeros are kept).
- **Explicit clock:** `ValidExpiration` and `ValidExpirationDate` take an explicit `time.Time` so checks are deterministic in tests instead of reading a hidden global clock.
- **Strict four-digit years:** Formatted expiration dates preserve the parsed four-digit year (for example, `0026-12` stays year `26` and fails range validation rather than being reinterpreted as `2026`). Two-digit `y` uses PHP's `00–69 -> 2000–2069`, `70–99 -> 1970–1999` pivot.
- **Validated custom brands:** `NewBrand(BrandSpec)` checks non-empty positive PAN and CVC lengths, explicit `Funding` and `Checksum`, and compiles `Pattern` at construction time. Anchor prefixes explicitly with `^`.

## Next steps

- Review all 15 built-in brands and custom specs in [Brands and direct API](brands-and-specs.md).
- Copy tested checkout and custom-brand examples from the [Cookbook](cookbook.md).
- Look up sentinel errors and `Key*` constants in [Troubleshooting](troubleshooting.md).
