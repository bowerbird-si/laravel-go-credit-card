# laravel-go-credit-card

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-credit-card/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-credit-card/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%200%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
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
| partial | 42 | 0 | 0 | 42 | 0 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

None yet. Every deliberate difference is listed here, with its reason. Until the package is implemented,
[`design/SPEC.md`](design/SPEC.md) lists the intended ones.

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
2 tests · 0 PHP fixtures (counted by `kit readme`)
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
