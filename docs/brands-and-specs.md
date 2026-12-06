# Brands and direct API

Use `Parse`, `Detect`, `BrandNamed`, custom `BrandSpec` definitions and direct CVC and expiration helpers in Go code outside or alongside Laravel forms.

## `Detect` vs `Parse`

- **`creditcard.Detect(value any) (Brand, bool)`:** recognizes the brand prefix after stripping ASCII whitespace (` `, `\t`, `\n`, `\r`, `\v`, `\f`) without running length or Luhn validation. Use `Detect` for live UI badges as the user types—never treat `Detect` as a valid card check.
- **`creditcard.Parse(value any) (Card, error)`:** recognizes the brand in priority order, verifies allowed characters, length and checksum (Luhn for every built-in except UnionPay), and returns an immutable `Card`.
- **`card.String()` / `card.GoString()`:** returns a redacted summary (for example `"Visa card, 16 digits"` or `"unvalidated card"` for the zero `Card`). The PAN itself is never retained or printed.

Parsing helpers (`Parse`, `Brand.Parse`, `Detect`) accept Go `string` and signed/unsigned integer types (including named types), and reject floats or `[]byte` with `ErrInvalidType` (the boolean `Valid*` helpers return `false` instead). Always prefer strings for card numbers and CVCs so leading zeros are kept.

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

Define private-label or closed-loop cards with `creditcard.NewBrand(BrandSpec{...})`:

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
```

- `Pattern` is a Go regular expression matched against normalized digits and is **not** implicitly anchored—start it with `^` when matching a prefix.
- `Funding` (`creditcard.Debit` or `creditcard.Credit`) and `Checksum` (`creditcard.Luhn` or `creditcard.NoChecksum`) must be set explicitly, and both length slices must be non-empty positive integers. `DisplayName` defaults to `Name`.
- Custom brands are validated directly via `fleet.Parse(...)` and `fleet.ValidCVC(...)`; they do not modify `creditcard.Detect` or `creditcard.Parse`.

## Direct CVC and expiration helpers

- `creditcard.ValidCVC(value)` — checks 3 or 4 ASCII digits.
- `creditcard.ValidCVCLength(value, lengths...)` — checks against explicit digit lengths.
- `creditcard.ValidCVCFor(number, cvc)` — fully parses `number` first, then checks `cvc` against that brand's CVC lengths.
- `creditcard.ValidExpiration(year, month, now)` — checks split two- or four-digit year and month against `now` (valid through the expiration month itself; two-digit year uses `now`'s century).
- `creditcard.ValidExpirationDate(value, format, now)` — checks a formatted string using supported PHP tokens (`Y y m n M F d j H i s` plus literal separators such as `/` and backslash escapes; `y` applies PHP's `00–69 -> 2000–2069`, `70–99 -> 1970–1999` pivot).

## Next steps

- Copy complete tested examples from the [Cookbook](cookbook.md).
- Review error constants and common fixes in [Troubleshooting](troubleshooting.md).
