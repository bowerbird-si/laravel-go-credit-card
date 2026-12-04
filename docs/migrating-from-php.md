# Migrating from PHP

This page will list each laravel-validation-rules/credit-card call and its Go equivalent, for code moving
from PHP. The package is not implemented yet, so the table is filled in as the implementation lands.

## What is already decided

The PHP package has four validation rules and one direct validator. Each gets a Laravel for Go rule
and a function that can be called without a framework:

| PHP | Go | State |
| --- | --- | --- |
| `CardNumber` | the card number rule | specified |
| `CardCvc` | the CVC rule, reading a sibling card-number field | specified |
| `CardExpirationYear` | the expiration year rule, reading a sibling month field | specified |
| `CardExpirationMonth` | the expiration month rule, reading a sibling year field | specified |
| `CardExpirationDate` | the expiration date rule, taking a PHP date format | specified |
| `ExpirationDateValidator::validate` | the direct year-and-month check | specified |

## Differences you will meet

- **Add `required`.** Laravel for Go skips a rule for a null or blank field, where the PHP package's
  rules run on null and fail. A field that must be filled needs `required` in front of the rule.
- **Card numbers never appear in errors.** The PHP package writes the number into its exception
  messages. This package never does.
- **Messages are English text.** The PHP package asks the translator for a `validation.credit_card.*`
  key and ships no translations. This package returns an English message and exports the keys as
  constants, so an application can use its own translations.
- **Whitespace is removed before the brand is recognised**, so a number with a leading space is
  accepted where PHP reports an unknown brand.
- **Keep card fields out of old form input.** Laravel for Go flashes a form's input back to the session
  on a validation redirect. List the card number and CVC fields in `web.Errors.DontFlash`, or they end
  up in the session.

The full list, with the reason for each, is in the README under "Differences from PHP".
