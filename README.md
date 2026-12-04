# laravel-go-credit-card

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-credit-card/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-credit-card/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%20587%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`laravel-validation-rules/credit-card`](https://github.com/laravel-validation-rules/credit-card): validate card numbers, expiration dates and CVC codes for Laravel for Go.

It aims to produce the same verdicts as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-credit-card
```

```go
package creditcard_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-credit-card"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(creditcard.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [laravel-validation-rules/credit-card](https://github.com/laravel-validation-rules/credit-card) 1.12.3 (commit `194f41f4fc7d`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 42 | 0 | 12 | 30 | 587 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Not implemented yet: these are the intended differences, decided in the specification
([`design/SPEC.md`](design/SPEC.md), section 7). Each becomes real with a test, and `parity.toml` marks
the ability `diverged`. They are the same differences the Rust port of this package makes.

- **No card data in errors.** The PHP package writes the full card number into its error messages. This
  package never puts a card number or CVC in an error, a message or a string form. (`card.errors-redacted`)
- **Whitespace is removed before the brand is recognised**, so ` 4111 1111 1111 1111` and
  `491 7300 8000 0000` give the same verdict as their compact forms. PHP matches the brand first and
  rejects a leading space or a space inside a prefix. (`factory.whitespace`)
- **One clock** supplies the century for two-digit years and the comparison date, and a NUL byte is
  invalid input. PHP mixes the system clock with the test clock and trims NUL bytes.
  (`expiration.year`, `expiration.month`)
- **A card is an immutable validated value.** A failed validation returns an error and no card, and
  `0` is checked as a one-digit number instead of being treated as unset. (`card.construct-and-state`)
- **Built-in brand rules are fixed and a custom brand is a typed specification.** PHP exposes a public
  static pattern on each card class that a program can change, and an empty marker interface.
  (`card.pattern-property`, `card.marker-contract`)
- **A custom card is a typed specification checked when it is built**, with the same checks as PHP's
  run-time checks on a subclass. (`card.custom-implementation`)
- **Both Hipercard prefix rules are anchored at the start of the number.** PHP's second rule matches
  anywhere in the string, so some longer numbers fail on length in PHP and match no brand here.
  (`brand.hipercard`)
- **The expiration date rule is stateless**, so each value gets its own failure message; a reused PHP
  rule reports the message of its previous failure. (`rule.card-expiration-date.messages`)
- **The date rule keeps the four-digit year as parsed**, treats a NUL byte and a format token it does
  not support as malformed input, and needs a format with at least one token. PHP expands years below
  100 to the current century, raises an uncaught error on NUL and parses every date-time token.
  (`rule.card-expiration-date`)
- **Rules return a default English message** and export PHP's translation keys as constants. PHP
  returns the key itself and ships no translations. (`rule.messages.translation`)
- **Rules do not run on a null value**: Laravel for Go skips a rule for a null or blank field, where
  PHP runs it on null. Add `required` for the PHP verdict.

## Provenance

This package is an independent implementation of the behaviour of
[laravel-validation-rules/credit-card](https://github.com/laravel-validation-rules/credit-card), which is licensed under Apache-2.0. It was written from
public specifications and from the observed behaviour of the PHP package, and contains no code from it.
The parity fixtures are outputs recorded by running the PHP package.

## Installation and configuration

See the [guide](docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-credit-card` | none | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
2 tests · 587 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [laravel-validation-rules/credit-card](https://github.com/laravel-validation-rules/credit-card); see [Provenance](#provenance).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
