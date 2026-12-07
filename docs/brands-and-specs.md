# Brands and direct API

Use `Parse`, `Detect`, `BrandNamed`, custom `BrandSpec` definitions and direct CVC and expiration helpers in Go code outside or alongside Laravel forms.

## `Detect` vs `Parse`

- **`creditcard.Detect(value any) (Brand, bool)`:** recognizes the brand prefix after stripping ASCII whitespace (` `, `\t`, `\n`, `\r`, `\v`, `\f`) without running length or Luhn validation. Use `Detect` for live UI badges as the user types—never treat `Detect` as a valid card check.
- **`creditcard.Parse(value any) (Card, error)`:** recognizes the brand in priority order, verifies allowed characters, length and checksum (Luhn for every built-in except UnionPay), and returns an immutable `Card`.
- **`brand.Parse(value any) (Card, error)`:** requires one specific brand looked up via `creditcard.BrandNamed("visa")` or created with `creditcard.NewBrand`.
- **`card.String()` / `card.GoString()`:** returns a redacted summary (for example `"Visa card, 16 digits"` or `"unvalidated card"` for the zero `Card`). The PAN itself is never retained or printed.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-credit-card"
)

func main() {
	// Live prefix hint while typing (does not validate length or Luhn):
	if hint, ok := creditcard.Detect("4111"); ok {
		fmt.Println(hint.Name(), hint.DisplayName(), hint.Funding()) // visa Visa credit
	}

	// Full validation across all 15 built-in brands:
	card, err := creditcard.Parse("4111 0000 0000 0008")
	if err != nil {
		return
	}
	fmt.Println(card.String())             // Visa card, 16 digits
	fmt.Println(card.Brand().ValidCVC("012"))  // true
	fmt.Println(card.Brand().ValidCVC("0123")) // false

	// Require one specific brand explicitly:
	visa, _ := creditcard.BrandNamed("visa")
	_, err = visa.Parse("4111 0000 0000 0008")
	fmt.Println(err) // <nil>
}
```

Parsing helpers (`Parse`, `Brand.Parse`, `Detect`) accept Go `string` and signed/unsigned integer types (including named types), and reject floats or `[]byte` with `ErrInvalidType` (the boolean `Valid*` helpers return `false` instead). Always prefer strings for card numbers and CVCs so leading zeroes are kept.

## Built-in brands and recognition order

`creditcard.Brands()` returns the 15 built-in brands in fixed recognition order (first matching prefix wins even if length or Luhn fails). Look up a brand by exact case-sensitive name with `creditcard.BrandNamed("visa")` and call `brand.Parse(value)` to require that specific issuer.

| Order | Name (`BrandNamed`) | Funding | Lengths | CVC lengths | Checksum |
| --- | --- | --- | --- | --- | --- |
| 1 | `dankort` | `Debit` | 16 | 3 | `Luhn` |
| 2 | `forbrugsforeningen` | `Debit` | 16 | 3 | `Luhn` |
| 3 | `maestro` | `Debit` | 12–19 | 3 | `Luhn` |
| 4 | `visaelectron` | `Debit` | 16, 17 | 3 | `Luhn` |
| 5 | `elo` | `Credit` | 16 | 3 | `Luhn` |
| 6 | `amex` | `Credit` | 15, 16 | 4 | `Luhn` |
| 7 | `dinersclub` | `Credit` | 14 | 3 | `Luhn` |
| 8 | `discover` | `Credit` | 16 | 3 | `Luhn` |
| 9 | `jcb` | `Credit` | 16–19 | 3 | `Luhn` |
| 10 | `hipercard` | `Credit` | 13, 16, 19 | 3 | `Luhn` |
| 11 | `mastercard` | `Credit` | 16 | 3 | `Luhn` |
| 12 | `unionpay` | `Credit` | 16–19 | 3 | `NoChecksum` |
| 13 | `visa` | `Credit` | 13, 16 | 3 | `Luhn` |
| 14 | `mir` | `Credit` | 16 | 3 | `Luhn` |
| 15 | `troy` | `Credit` | 16 | 3 | `Luhn` |

## Custom brands with `NewBrand`

Define private-label, gift or fleet cards with `creditcard.NewBrand(BrandSpec{...})`:

```go
fleet, err := creditcard.NewBrand(creditcard.BrandSpec{
	Name:        "acme_fleet",
	DisplayName: "Acme Fleet",
	Funding:     creditcard.Credit,
	Pattern:     `^9012`,
	Lengths:     []int{16},
	CVCLengths:  []int{3},
	Checksum:    creditcard.NoChecksum,
})
if err != nil {
	return err
}

card, err := fleet.Parse("9012 0000 0000 1234")
fmt.Println(card.String(), fleet.ValidCVC("999"), err) // Acme Fleet card, 16 digits true <nil>
```

- `Pattern` is a Go regular expression matched against normalized digits and is **not** implicitly anchored—start it with `^` when matching a prefix.
- `Funding` (`creditcard.Debit` or `creditcard.Credit`) and `Checksum` (`creditcard.Luhn` or `creditcard.NoChecksum`) must be set explicitly, and both length slices must be non-empty positive integers. `DisplayName` defaults to `Name`.
- Custom brands are validated directly via `fleet.Parse(...)` and `fleet.ValidCVC(...)`; they do not modify `creditcard.Detect` or `creditcard.Parse`.

## Direct CVC and expiration helpers

Use these standalone helpers outside Laravel validation, passing an explicit `time.Time` so expiration checks stay deterministic in services and tests:

| Helper | Purpose |
| --- | --- |
| `creditcard.ValidCVC(value)` | Checks 3 or 4 ASCII digits |
| `creditcard.ValidCVCLength(value, lengths...)` | Checks against explicit digit lengths |
| `creditcard.ValidCVCFor(number, cvc)` | Fully parses `number` first, then checks `cvc` against that brand's CVC lengths |
| `creditcard.ValidExpiration(year, month, now)` | Checks split two- or four-digit year and month against `now` (two-digit year uses `now`'s century) |
| `creditcard.ValidExpirationDate(value, format, now)` | Checks a formatted string against `now` using PHP tokens (`Y y m n M F d j H i s`, literals and `\` escapes; `y` applies PHP's `00`–`69` / `70`–`99` pivot) |

```go
now := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

fmt.Println(creditcard.ValidCVC("012"))                              // true
fmt.Println(creditcard.ValidCVCLength("0123", 4))                    // true
fmt.Println(creditcard.ValidCVCFor("4111 0000 0000 0008", "012"))    // true
fmt.Println(creditcard.ValidExpiration("26", "12", now))             // true
fmt.Println(creditcard.ValidExpirationDate("12/26", "m/y", now))     // true
```

A card remains valid through the end of its expiration month (`ValidExpiration("26", "12", now)` succeeds throughout December 2026).

## Next steps

- Wire all 11 Laravel rule constructors and `DontFlash` in [Validation rules](rules.md).
- Copy complete tested examples from the [Cookbook](cookbook.md).
- Review error constants and common fixes in [Troubleshooting](troubleshooting.md).
