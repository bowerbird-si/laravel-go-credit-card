# laravel-go-credit-card

Validate credit card numbers, CVC codes, and expiration dates in Go and Laravel for Go with redacted errors.

Port of [laravel-validation-rules/credit-card](https://github.com/laravel-validation-rules/credit-card) 1.12.3. Errors, messages, and string output never contain the card number or CVC. Use direct Go helpers for service logic or attach typed rules to Laravel for Go forms.

## Start

| If you want to… | Read |
| --- | --- |
| Install the module, validate a checkout form and exclude card fields from old input | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Attach the 11 card, CVC and expiration rules, customize messages by key and configure `DontFlash` | [Validation rules](rules.md) |
| Understand built-in brands, `Detect` vs `Parse`, custom `BrandSpec` and direct expiration checks | [Brands and direct API](brands-and-specs.md) |

## Cookbook

| If you want to… | Read |
| --- | --- |
| Copy tested Go recipes for UI detection, required brands, custom specs, fixed-clock dates and nested checkouts | [Cookbook](cookbook.md) |

## Reference

| If you want to… | Read |
| --- | --- |
| Look up typed errors, message keys, brand lengths and common fixes | [Troubleshooting](troubleshooting.md) |

## Migrating

| If you want to… | Read |
| --- | --- |
| Replace PHP calls and preserve validation message keys in Go | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
