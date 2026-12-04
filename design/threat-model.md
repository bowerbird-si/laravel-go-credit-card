# Threat model

Card numbers (PANs) and security codes (CVCs) enter through direct validation
calls and Laravel form rules. Expiration values and date formats can also be
malformed or arbitrarily long.

## Sensitive input and diagnostics

Validation errors carry a fixed category. Laravel rules produce fixed message
templates or application-supplied messages and never interpolate submitted
values. A successfully validated card retains only brand metadata and digit
count. An explicit PAN supplied to a CVC rule is validated at construction and
reduced to the allowed CVC lengths. Rules do not store submitted CVCs. The
package writes no logs and makes no network requests.

Laravel can store submitted values in the session when a browser form fails.
Applications must configure `web.Errors.DontFlash` for both PAN and CVC field
paths. The redirect integration test exercises that configuration and inspects
old input. Application logging, telemetry and session configuration remain
outside the package boundary.

## Malformed input and resource use

Prefix recognition scans ASCII bytes with bounded storage. Custom brands may
accept lengths above 19 and allocate a normalized string when removing whitespace. Brand matching uses
deterministic prefix checks. Number length is checked before the Luhn checksum.
CVC and expiration parsing validate digit widths and reject invalid types and
control bytes. The formatted date parser matches supported tokens from left to
right, validates the Gregorian date and checks its canonical representation.
Calendar comparisons use one supplied clock. Committed fuzz seeds exercise
each reader with malformed, oversized and valid inputs.

## Scope of validation

The checks establish format and checksum plausibility. Issuer verification,
authorization and payment processing belong to the payment provider. UnionPay
skips Luhn to match the pinned behavior.
