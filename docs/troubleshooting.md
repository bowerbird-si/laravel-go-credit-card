# Troubleshooting

Look up typed `creditcard.Error` constants, Laravel message keys and fixes for common parsing, rule and custom-brand issues.

Match package errors with `errors.Is`. Errors never include the card number or CVC.

## Error constant reference (`creditcard.Error`)

| Constant | When it is returned | Fix |
| --- | --- | --- |
| `creditcard.ErrCardNotFound` | `Parse` did not match any built-in brand prefix (including blank input) | Verify digits or use a custom `Brand` |
| `creditcard.ErrInvalidType` | Non-string, non-integer value (such as float or `[]byte`) passed to `Parse` / `Brand.Parse` | Pass a string (recommended) or integer |
| `creditcard.ErrEmpty` | Explicit `Brand.Parse` received empty input after ASCII whitespace stripping (`Parse` returns `ErrCardNotFound` instead) | Require non-empty input before calling |
| `creditcard.ErrCharacters` | Non-ASCII-digit characters (such as `-`, letters or NBSP) remain after stripping ASCII whitespace | Strip hyphens in your UI/normalizer if you want to allow dashed input |
| `creditcard.ErrLength` | Digit count does not match the recognized brand's lengths, or `NewBrand` got missing/non-positive `Lengths` | Check allowed brand lengths in [Brands and direct API](brands-and-specs.md) and pass positive `Lengths` |
| `creditcard.ErrChecksum` | Luhn check failed (every built-in except UnionPay requires Luhn), or `NewBrand` got an unset `Checksum` | Re-enter card digits, or set `creditcard.Luhn` / `creditcard.NoChecksum` in `BrandSpec` |
| `creditcard.ErrPattern` | Explicit `Brand.Parse` pattern did not match, or `NewBrand` got an empty or invalid regexp `Pattern` | Provide a non-empty regexp anchored with `^` |
| `creditcard.ErrFunding` / `ErrName` / `ErrCVCConfig` | Invalid `BrandSpec` passed to `NewBrand` (missing `Funding`, empty `Name`, missing/non-positive `CVCLengths`) | Set explicit `Name`, `Funding`, `Checksum`, `Lengths` and `CVCLengths` |

## Message key constants (`MessageFor`)

Pass these constants to `Rule.MessageFor(key, text)` (note that `.Message(text)` overrides all keys on that rule):

- `KeyCardInvalid`, `KeyLengthInvalid`, `KeyChecksumInvalid` (note `KeyPatternInvalid` is exported for PHP parity and unused by `Number()`)
- `KeyCVCInvalid`
- `KeyExpirationYearInvalid`, `KeyExpirationMonthInvalid`, `KeyExpirationDateInvalid`, `KeyExpirationDateFormatInvalid`

## Common symptoms and fixes

### Validation passes on a blank or NBSP-only CVC field

- **Cause:** Card rules are non-implicit, so Laravel for Go skips them for missing, null or whitespace-only fields (including Unicode whitespace such as NBSP). By contrast, direct `creditcard.ValidCVC` rejects NBSP.
- **Fix:** Always pair mandatory fields with `rule.Required` in `rule.Field(&f.CVC, rule.Required, creditcard.CVC())`.

### `creditcard.Rule{}` zero value fails with a configuration error

- **Cause:** A zero-value `creditcard.Rule` has no check attached and reports itself as unconfigured.
- **Fix:** Construct rules via `creditcard.Number()`, `CVC()`, `CVCFrom(...)`, `CVCFor(...)`, `ExpirationDate(...)`, `ExpirationYear()` or `ExpirationMonth()`.

### Custom `BrandSpec` matches numbers that contain the prefix in the middle

- **Cause:** `BrandSpec.Pattern` is a standard Go regular expression and is **not** anchored automatically.
- **Fix:** Start prefix patterns with `^` (for example `` `^9012` ``).

### `creditcard.Detect` returned `true`, but `creditcard.Parse` returned an error

- **Cause:** `Detect` checks only the brand prefix; it does not check length or Luhn checksum.
- **Fix:** Use `Detect` only for UI brand icons and always validate submissions with `Parse` or `creditcard.Number()`.

### Failed checkout redirects flash card numbers or CVCs into the session

- **Cause:** Laravel flashes submitted input on validation redirects unless fields are excluded.
- **Fix:** Add card and CVC paths (including wildcard paths such as `"cards.*.cvc"`) to `laravel.Options{Errors: web.Errors{DontFlash: ...}}`.

### Card number with hyphens (`4111-0000-0000-0008`) fails with `ErrCharacters`

- **Cause:** Normalization strips ASCII whitespace (` `, `\t`, `\n`, `\r`, `\v`, `\f`), not hyphens (`-`) or non-breaking spaces (NBSP).
- **Fix:** Strip hyphens in your frontend mask or input normalizer before calling `Parse` or validating if your checkout UI formats card numbers with dashes.

### `ExpirationDate("m/U")` rejects every input with `KeyExpirationDateFormatInvalid`

- **Cause:** Supported format tokens are `Y y m n M F d j H i s`, backslash escapes and literal separators (such as `/`, `-` and spaces), with at least one token required. An unsupported format string does not fail `ExpirationDate(...)` at construction time; instead every submitted value fails with `KeyExpirationDateFormatInvalid`.
- **Fix:** Restrict format strings to the supported tokens and test them once against `creditcard.ValidExpirationDate` in unit tests.

### Two-digit year `"70"` fails in `ExpirationDate("m/y")` even in 2026

- **Cause:** The `y` token in `ExpirationDate` and `ValidExpirationDate` follows PHP's pivot (`00`–`69` → `2000`–`2069`, `70`–`99` → `1970`–`1999`), so `"70"` parses as `1970` and fails as expired.
- **Fix:** Use four-digit `Y` for dates beyond 2069, or split fields (`ExpirationYear` and `ExpirationMonth`), where two-digit years use the current century.

## Next steps

- Review all 11 rule constructors and message keys in [Validation rules](rules.md).
- Review built-in brands and direct helpers in [Brands and direct API](brands-and-specs.md).
- Copy tested examples from the [Cookbook](cookbook.md).
