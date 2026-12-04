# Credit card validation: specification

This document specifies what `laravel-go-credit-card` does. It is written for an implementer who has
never read the PHP package `laravel-validation-rules/credit-card` and must not read it. It contains no
code and nothing copied from that package. Brand number ranges are stated as number ranges with a public
source for each. Test numbers are described by how they are built. Where a rule is too detailed to state
in prose (the Elo ranges), the specification names the public source and the parity fixtures pin the
behaviour: fixtures are output recorded by running the PHP package.

**Behaviour followed:** `laravel-validation-rules/credit-card` 1.12.3, commit
`194f41f4fc7d8078e3c1dba84faa30bc9c9add13`, observed on PHP 8.5 with Laravel 13.45.0. That package is
licensed Apache-2.0. This port is an independent implementation under MIT, written from public
specifications and from the observed behaviour.

## Contents

1. What the package does
2. Public specifications
3. Values
4. Brands
5. Checks and outcomes
6. Rules for Laravel for Go
7. Intended differences from the PHP package
8. Privacy and security
9. Fixtures
10. Log

## 1. What the package does

The package answers four questions about a payment card. Each is available as a Laravel validation rule
and as a function called directly, without a framework.

1. **Card number.** Is this a well-formed number of a known card brand?
2. **Card verification code (CVC).** Is the security code the right shape for that card's brand?
3. **Expiration.** Has the card expired? Asked as a year with a month, a month with a year, or one
   formatted date.
4. **Brand metadata.** For a recognised number: the brand, its display name, and whether the product is
   debit or credit.

A number is *recognised* when its leading digits fall in a known brand's range. It is *valid* when it
also has a length the brand allows and passes the Luhn checksum, unless the brand is exempt. Validation
never contacts a payment network and never says whether the card exists.

## 2. Public specifications

- **ISO/IEC 7812-1:2017**, Identification cards, Identification of issuers, Part 1: Numbering system
  (https://www.iso.org/standard/70484.html). A primary account number (PAN) has 8 to 19 digits: an
  issuer identification number (IIN) of six or eight digits at the start, an individual account
  identifier, and one check digit at the end.
- **The Luhn algorithm** (Annex B of ISO/IEC 7812-1; Hans Peter Luhn, US Patent 2,950,048, public
  domain). Starting at the check digit, the rightmost one, and moving left, double every second digit.
  When doubling gives a two-digit number, subtract nine. The number passes when the sum of all digits is
  a multiple of ten. Leading zeros do not change the result. The checksum catches every single-digit
  error and every swap of adjacent digits except 09 and 90.
- **Issuer identification number ranges.** The ISO register is not public. The ranges in section 4 are
  the networks' published ranges as summarised, with citations to the networks' own documents, in the
  issuer identification number table of Wikipedia's article *Payment card number*
  (https://en.wikipedia.org/wiki/Payment_card_number). Examples of the cited documents: American Express,
  *Guide to checking card faces*; Mastercard, *Mastercard Rules* and the 2-series BIN notice; Discover,
  *Integrated Payment Providers Product and Range Compliance*; Nets, *Technical Reference Guide* (Dankort).
  Where the observed behaviour of the PHP package is narrower or wider than the published range, section
  4.2 records the difference. The implementer reproduces the observed behaviour, because applications
  moving from PHP rely on the same verdicts.

## 3. Values

### 3.1 Card numbers

A card number is text or an integer.

- **Text** is ASCII digits, optionally with ASCII whitespace: space, tab, line feed, carriage return,
  vertical tab, form feed. Whitespace is removed before any check.
- Any other character makes the number invalid: hyphens, dots, letters, signs, non-breaking spaces,
  other Unicode spaces, other control characters, and non-ASCII digits such as Arabic-Indic or fullwidth
  digits. A decimal point or exponent inside otherwise numeric text (`4.1111…`, `4e1111…`) is invalid
  for the same reason.
- An **integer** is converted to decimal text and read as text.
- **Rejected before any check**: null, a boolean, a floating-point number (also one with an integral
  value, such as `4111.0`), an array, an object.
- **Empty or whitespace-only text** is an unknown brand.

### 3.2 Card verification codes

A CVC is text or an integer, and is three or four ASCII digits.

- Text may start with zero: `012` is valid.
- An integer is valid only with three or four decimal digits, so 100 to 9999.
- Invalid: empty text, one or two digits, five or more digits, any non-digit character (a space at
  either end, a newline, a sign, a decimal point, an exponent), a negative integer, a float, a boolean,
  null, an array.
- The direct check takes an explicit list of allowed lengths and defaults to three and four. An empty
  list accepts nothing. Explicit positive lengths have no package maximum.

### 3.3 Expiration year and month

Each is text or an integer. Any other type (null, float, boolean, array) fails the whole check.
Integral floats also fail. PHP's direct validator raises a type error in strict calls and coerces
integral floats to decimal text in coercive calls. The fixtures use the input tag to distinguish
a float from an integer even when their JSON spellings coincide.

**Year.** Leading and trailing ASCII spaces, tabs, CR, LF and vertical tabs are removed. A two-digit year gets the first two digits of the
current year in front of it: in 2026, `26` and `2026` both mean 2026, `99` means 2099 and `00` means
2000. The result must be exactly four digits beginning with the current century. A year that passed
since 1999 is accepted by this rule and rejected later, by the expiration check. Invalid here: one digit,
three digits, five or more digits, letters, a sign, an empty value.

**Month.** The same leading and trailing whitespace is removed. A one-digit month gets a leading zero, so `1` and `01` both mean
January. A valid month is `01` to `12`. Invalid: empty, `0`, `00`, `13` and above, three or more digits,
letters.

**Together.** The pair is valid when both parts are valid and the card has not expired. A card is valid
through the last moment of its expiration month. On 31 December 2026 at 23:59:59 a card expiring 12/2026
is valid; on 1 January 2027 at 00:00:00 it is not. Only year and month are compared, so on 31 January
2026 a card expiring 02/2026 is valid although February is shorter. A date in a month with too many
days for its month (31 April, 29 February of a common year) is handled in section 3.4.

**Clock.** The current date comes from the application clock of Laravel for Go, so a test can freeze it.

### 3.4 Formatted expiration dates

One text value holds the year and the month, laid out by a PHP date format string such as `m/y`, `m/Y`,
`Y-m`, `Ym`, `mY` or `Y-m-d`. The value must be text: an integer is rejected, with the format error.

**Tokens.** `Y` four-digit year, `y` two-digit year, `m` two-digit month, `n` one- or two-digit month,
`M` abbreviated English month name (`Jan` to `Dec`), `F` full English month name, `d` two-digit day,
`j` one- or two-digit day, and `H`, `i`, `s` for two-digit hours (00–23), minutes and seconds (00–59).
A backslash escapes the next byte. Unescaped unsupported ASCII letters, digits and the special
format bytes `!|+#?;` give a format error. Other bytes are literal separators. NUL, form feed,
vertical tab and line feed in the value are invalid. Missing fields take the defaults of
1970-01-01 00:00:00.

**Reading.** The value is read from the left. A numeric token takes as many digits as it can, up to its
width, and never gives any back. With the format `nY`, the value `12027` is month 12 and year `027`, and
the value `2026` is month 20. A literal matches exactly one character: a space in the format matches one
space, not a tab and not two spaces.

**Round trip.** After reading, the date is written out again in the same format and must equal the value
character for character. This is the main test that the value has the intended format. A leading zero in an unpadded month or day causes a mismatch. A year formatted with `Y`
keeps all four digits, so `0026-12` round-trips but fails expiry. Month names must match in case: `jan 30` fails the format `M y`.

**Fields out of range** make the value a format error: month 13 or 14, 30 February, 31 April, 29 February
of a common year. So does any text the tokens cannot read.

**Two-digit years** in a formatted date follow the pivot PHP uses for two-digit years: `00` to `69` are
2000 to 2069 and `70` to `99` are 1970 to 1999. So `05/70` is in the past and `05/69` is 2069. The
plain year-and-month check in section 3.3 differs: there `70` means 2070. The PHP package behaves this
way and the port keeps it.

**Verdicts.** When the value is read and round-trips, its year and month go through section 3.3 and the
verdict is *valid* or *date invalid*. Otherwise the verdict is *format invalid*. They are different
error categories because applications show different messages.

## 4. Brands

### 4.1 The fifteen brands

The order is the order in which a number's leading digits are tried, and it matters: the first brand
whose range matches wins, even when a later brand would match too. Debit products are tried before
credit products.

| # | Brand | Leading digits | Lengths | CVC digits | Luhn | Type |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Dankort | `5019` | 16 | 3 | yes | debit |
| 2 | Forbrugsforeningen | `600` | 16 | 3 | yes | debit |
| 3 | Maestro | `5018`, `502`, `503`, `505`, `56`, `57`, `58`, `61`, `639`, `67`, `68`, `69` | 12 to 19 | 3 | yes | debit |
| 4 | Visa Electron | `4026`, `417500`, `4405`, `4508`, `4844`, `4913`, `4917` | 16 or 17 | 3 | yes | debit |
| 5 | Elo | the Elo ranges in section 4.3 | 16 | 3 | yes | credit |
| 6 | American Express | `34` or `37`, then at least one digit | 15 or 16 | 4 | yes | credit |
| 7 | Diners Club | `300` to `305`, `360` to `369`, `380` to `389`, each followed by at least one digit | 14 | 3 | yes | credit |
| 8 | Discover | `6011`, `622126`, `622925`, `644` to `649`, `65` | 16 | 3 | yes | credit |
| 9 | JCB | `2131`, `1800`, or `35` followed by at least three digits | 16 to 19 | 3 | yes | credit |
| 10 | Hipercard | `606282` followed by at least ten digits, or `3841` followed by at least fifteen digits | 16 or 19 | 3 | yes | credit |
| 11 | Mastercard | `50`–`55`, `2221`–`2229`, `223`–`229`, `23`–`26`, `270`–`271`, or `2720` | 16 | 3 | yes | credit |
| 12 | UnionPay | `62`, except `622126` and `622925` | 16 to 19 | 3 | **no** | credit |
| 13 | Visa | `4` | 13 or 16 | 3 | yes | credit |
| 14 | Mir | `220` | 16 | 3 | yes | credit |
| 15 | Troy | `9`, except `979200` and `979289` | 16 | 3 | yes | credit |

Elo's ranges are in section 4.3.

Hipercard declares lengths 13, 16 and 19. The `606282` rule recognizes inputs with at least
16 digits, so 17, 18 and 20 digits fail on length. A 13-digit candidate can reach the pattern
check only in direct validation. The suffixes required by the table consist of ASCII digits.
For all other branches, the complete listed prefix is sufficient for recognition.

Display names: Dankort, Forbrugsforeningen, Maestro, Visa Electron, Elo, American Express, Diners Club
International, Discover, JCB, Hipercard, Mastercard, Union Pay, Visa, Mir, Troy.

### 4.2 Public sources, and where behaviour differs from them

Sources, each cited in the Wikipedia table named in section 2: Dankort `5019` (Nets); American Express
`34`, `37`, 15 digits and a four-digit security code (American Express); Diners Club `30`, `36`, `38`
(Diners Club, Discover); Discover `6011`, `644` to `649`, `65`, and the China UnionPay co-brand range
622126 to 622925 (Discover); JCB 3528 to 3589 and the co-brand prefixes `2131` and `1800` (JCB);
Mastercard `51` to `55` and 2221 to 2720 (Mastercard); China UnionPay `62`, 16 to 19 digits (China
UnionPay); Visa `4` (Visa); Visa Electron `4026`, `417500`, `4844`, `4913`, `4917` (Visa); Mir 2200 to
2204 (NSPK); Troy `9792` (BKM); Maestro `5018`, `5020`, `5038`, `5893`, `6304`, `6759`, `6761`, `6762`,
`6763`, 12 to 19 digits (Maestro).

The behaviour differs from these published ranges as follows. Each is the observed behaviour of the PHP
package, and the port reproduces it.

- **Maestro** matches the broader `502`, `503` and `505` prefixes along with the other prefixes
  in the table. Numbers beginning with `506`, `507` or `508` reach Mastercard except for the
  Elo range `506699`–`506778`.
- **Visa Electron** also matches `4405` and `4508`.
- **JCB** recognizes `35` followed by three digits, a wider range than the published 3528 to 3589.
- **Discover** matches only the two six-digit prefixes `622126` and `622925` of the co-brand range. The
  numbers in between, `622127` to `622924`, are recognised as **UnionPay**, which skips the Luhn check. Both Discover endpoints are excluded from direct UnionPay validation.
- **Mastercard** recognizes the short 2-series prefixes shown in the table. It also matches `50` to `55` although the published
  range is `51` to `55`: `50` followed by anything is Mastercard unless an earlier debit brand matches
  first.
- **Troy** matches every 16-digit number that starts with `9` except those starting `979200` or
  `979289`. Its published range is `9792`. So a valid-checksum number `9000…` of 16 digits is accepted
  as Troy, and real Troy numbers starting `979200` or `979289` are an unknown brand.
- **Hipercard** has a second range, for numbers starting `3841`, in its definition. Through brand
  detection that range never decides anything: a number starting `3841` is claimed first by Diners Club
  (`380` to `389`), which then rejects it because it has 19 digits and Diners Club allows 14. So
  `3841…` of 19 digits is **Diners Club with an invalid length**. The PHP package has a further defect
  in this range (it is not tied to the start of the number) that lets some 23-digit numbers containing
  `3841` be recognised as Hipercard and fail on length. The port does not reproduce that defect: such a
  number is an unknown brand (difference 7 in section 7).
- **Forbrugsforeningen** `600`, **Mir** `220` (wider than 2200 to 2204) and **Visa Electron** `4917`
  are as observed.

### 4.3 Elo

Elo is a Brazilian card brand whose published issuer identification numbers form a long list of
specific six-digit ranges. The implementer reproduces exactly the set the fixtures pin for the
`brand.elo` ability in `brands.json` and `recognition.json`. The expanded fixtures include the
endpoints of every Elo range and most immediate outside neighbors. Public sources that describe Elo's ranges (Elo's own issuer
documentation and public BIN databases) explain where the ranges come from; when a public range and a
fixture disagree, the fixture wins, because the port follows observed behaviour.

What the public sources and the fixtures together say about Elo, in outline:

- Elo ranges sit under these leading digits: `4011`, `4312`, `4389`, `4514`, `4573`, `4576`, `5041`,
  `5067`, `509`, `6277`, `6362`, `6363` and `650` to `655`. Each range is narrower than its leading
  digits: not every number starting with them is Elo.
- Elo is tried after Maestro and Visa Electron and before Visa, Discover and UnionPay. So an Elo number
  whose first digits an earlier debit brand also matches is that earlier brand. An Elo number under
  `4`, `50` or `65` is Elo rather than Visa, Discover or Mastercard, and Elo's `6277…` and `636…`
  ranges are Elo rather than UnionPay.

## 5. Checks and outcomes

### 5.1 Outcome categories

| Category | Meaning |
| --- | --- |
| `card_not_found` | Recognition matched no brand |
| `invalid_type` | The value is neither text nor an integer |
| `empty` | No card number is set, or it is `0` or only whitespace |
| `characters` | The number contains a byte that is not an ASCII digit |
| `length` | The number of digits is not one the brand allows. For a custom brand: the length list is missing |
| `checksum` | The Luhn check failed. For a custom brand: the checksum flag is missing |
| `pattern` | Digits, length and checksum pass, but the number does not start with one of the brand's prefixes |
| `type`, `name`, `cvc_config` | A custom brand has no valid product type, name or CVC length list |
| `php_value_error`, `php_type_error` | PHP raised an uncaught runtime error. The port returns a validation failure instead |

The order of checks for a number is: type, then (when a brand is named rather than detected) empty, then
characters, then length, then checksum, then, only when the brand is named, pattern. The first failure
is the outcome.

### 5.2 Recognising a brand and validating a number

Given a number, remove ASCII whitespace, find the first brand in the order of section 4.1 whose range
matches the leading digits, and run the checks in the order above for that brand.

### 5.3 Validating against one named brand

A caller names a brand and gives a number. The same checks run, without brand detection, and a
well-formed number outside the brand's range ends as `pattern`. A custom brand's definition is checked
when the brand is built (section 5.4), before any number is looked at.

A validated card is an immutable value: the brand and a number that passed every check. A number that
fails produces an error and no card, so there is no half-updated object to query afterwards and no
failed number kept anywhere. This is difference 13 in section 7. The PHP package instead keeps a
number that failed on the object and reports the same failure again on the next query, and treats the
text `0` as no number at all.

### 5.4 Custom brands

A caller defines a brand with: a product type that is exactly `debit` or `credit`; a non-empty name; a
recognition rule; a non-empty list of allowed number lengths; a non-empty list of allowed CVC lengths;
and whether the Luhn check applies. A display name is optional; without one the brand's name is used.

The definition is checked when the brand is built, in this order, and the first fault is the error:
product type (`type`), name (`name`), recognition rule (`pattern`), number lengths (`length`), CVC
lengths (`cvc_config`), checksum flag (`checksum`). Custom PAN and CVC lengths must be positive integers
and have no package maximum. Built-in brand definitions are fixed.

### 5.5 CVC against a card number

Given a card number and a CVC: detect the brand from the card number and validate the number fully, as in
section 5.2. When that fails for any reason, including a card number of the wrong type, the answer is
false, whatever the CVC is. When the number is valid, the CVC must be all digits with a length the brand
allows: four for American Express, three for every other brand.

### 5.6 Card verification code length

The direct check of section 3.2, with no brand: all digits, and the length in the allowed list.

## 6. Rules for Laravel for Go

The checks become validation rules for Laravel for Go. They go on struct fields in a form's `Rules`
method and are run by the framework's validator.

### 6.1 The five rules

- **Card number rule.** No configuration.
- **CVC rule.** Needs the card number. In a form it reads a sibling field, `card_number` by default. A
  caller who already has a number can pass it explicitly.
- **Expiration year rule.** Needs the month: a sibling field, `expiration_month` by default, or a given
  value.
- **Expiration month rule.** Needs the year: a sibling field, `expiration_year` by default, or a given
  value.
- **Expiration date rule.** Takes the PHP date format.

### 6.2 Messages

| Failure | Key the PHP package asks the translator for | Default English text |
| --- | --- | --- |
| Invalid card (unknown brand, invalid characters, wrong type) | `validation.credit_card.card_invalid` | The :attribute is not a valid card number. |
| Invalid length | `validation.credit_card.card_length_invalid` | The :attribute is not a valid card number length. |
| Invalid checksum | `validation.credit_card.card_checksum_invalid` | The :attribute is not a valid card number (checksum). |
| Invalid CVC | `validation.credit_card.card_cvc_invalid` | The :attribute is not a valid security code. |
| Invalid expiration year | `validation.credit_card.card_expiration_year_invalid` | The :attribute is not a valid expiration year. |
| Invalid expiration month | `validation.credit_card.card_expiration_month_invalid` | The :attribute is not a valid expiration month. |
| Expired or out-of-range date | `validation.credit_card.card_expiration_date_invalid` | The :attribute is not a valid expiration date. |
| Unreadable date | `validation.credit_card.card_expiration_date_format_invalid` | The :attribute is not a valid date. |

Both ports of this package, Rust and Go, use these same eight texts, so an application gets the same
message from either. The owner of the fixtures pins them; a change is agreed with the owner first.

A ninth key, `validation.credit_card.card_pattern_invalid`, is defined by the PHP package and never
used. The port exports it and does not use it either.

The PHP package ships no translations, so without a translation of its own an application sees the raw
key. The port exports each key as a constant and gives each rule an English default message with an
`:attribute` placeholder. A caller can replace the message of a rule as a whole, and for the card number
rule and the date rule separately per failure kind, so an application can emit the keys instead. A
message never contains the submitted value.

### 6.3 Which failures give which message

- **Card number rule:** unknown brand, wrong type and invalid characters give the *invalid card*
  message; length and checksum have their own.
- **CVC rule:** one message for every failure.
- **Year and month rules:** one message each, also when the value or the sibling value has the wrong
  type.
- **Date rule:** *format invalid* when the value has the wrong type, cannot be read, or does not
  round-trip; *date invalid* when it round-trips and the date is expired or out of range.

### 6.4 What the framework gives a rule

These facts were measured on `go.laravel.com` v0.2.0 and the implementer can rely on them.

- **Skipped values.** A rule that does not declare itself implicit is skipped when the field is missing
  or when its value is blank: null, the empty string, or a string of whitespace only, by Go's definition
  of whitespace (Unicode). So the port's rules are never called for missing, null, empty or
  whitespace-only input, and `required` is the caller's job.
- **Difference from PHP.** The PHP framework skips a rule for a blank string: `""`, spaces, tab,
  newline. It *runs* the rule for a null value, which then fails with the rule's message unless the
  field is also marked nullable. The Go framework, like the Rust framework, skips null. So a form with
  a null card number passes the card number rule in Go and fails it in PHP. This is difference 10 in
  section 7: the owner's `differences.json` lists the case `validator-null-without-nullable-fails`
  with the passing result the port must give, and every other blank or null case in the fixtures
  (blank strings skipped, null with `nullable` skipped, `required` winning) has the same result in
  Go as in PHP. An application that needs the PHP verdict adds `required`.
- **Whitespace definitions differ.** The PHP framework treats a string of these characters, and only
  these, as blank: space, tab, newline, carriage return, null byte, vertical tab. Go treats a string of
  null bytes as *not* blank (the rule runs) and a string of non-breaking spaces (U+00A0) or other
  Unicode spaces as blank (the rule is skipped). The port keeps the framework's behaviour and documents
  it. A non-breaking space *inside* a card number is not removed and makes the number invalid, in both.
- **JSON numbers** arrive as `float64` when the field is not typed, so a card number sent as a JSON
  number to an untyped field is a float and fails with the *invalid card* message. The same number as a
  JSON string passes. This matches PHP only when the PHP field is typed as an integer, where a whole
  JSON number is an integer and passes.
- **Arrays and objects** reach the rule, which fails them with its own message.
- **A value that could not be bound** to the field's Go type (text for an `int` field) gets the
  framework's own error and the rule is not run.
- **Sibling values.** The framework resolves a sibling field by its path relative to the field being
  validated, including inside nested structs and lists. A missing sibling is blank by the rules above.

### 6.5 Types the rules accept

- The card number rule accepts text and integers, and fails anything else with *invalid card*.
- The CVC, year and month rules accept text and integers for both the value and the sibling value, and
  fail anything else with their own message.
- The date rule accepts text only: an integer fails with *format invalid*. The check of section 3.4
  could read an integer; the rule does not. This is the observed behaviour.

## 7. Intended differences from the PHP package

Each is a deliberate change. Each becomes a `diverged` row in `parity.toml` and an entry in the README's
"Differences from PHP", and each has a test.

1. **No card data in errors.** The PHP package writes the full card number into its error messages. The
   port never includes a card number or CVC in an error, a message, a log line or a string form. An
   error is its category and nothing else. (`card.errors-redacted`)
2. **Whitespace removed before brand detection.** The PHP package matches brands before it removes
   whitespace, then removes it. So `4111 1111 1111 1111` passes, but ` 4111 1111 1111 1111` with a
   leading space is an unknown brand, and `491 7300 8000 0000` is recognised as Visa rather than Visa
   Electron, because the space breaks the prefix. The port removes whitespace first, so all of these give
   the same verdict as their compact form. (`factory.whitespace`)
3. **One clock.** The PHP package reads the current century from the system clock and the current date
   from a separately adjustable clock. The port reads both from the application clock. (`expiration.year`,
   `expiration.boundaries`)
4. **Rules keep no state between calls.** The PHP date rule remembers the message of its last failure
   and repeats it for the next value even when that failure has another cause. The port derives the
   message from the current value alone, and a rule can be reused. (`rule.card-expiration-date.messages`)
5. **A null byte is not whitespace.** In the PHP package a null byte at the end of a year or month is
   trimmed away, so a month of `1` followed by a null byte is January and `10` followed by one is
   October. The port rejects a year or month that contains a null byte. (`expiration.year`,
   `expiration.month`)
6. **Four-digit years stay four digits.** In the PHP package `0026-12` in the format `Y-m` reads as year
   26, which becomes 2026, and passes. The port keeps the four-digit year 0026 and reports *date invalid* for the reference date.
   (`rule.card-expiration-date`)
7. **Hipercard's untied second range is not reproduced.** See section 4.2: a long number that contains
   `3841` after its start is an unknown brand in the port, not Hipercard with an invalid length.
   (`brand.hipercard`)
8. **Empty and literal-only formats are a format error.** A format with no token (only separators)
   gets *date invalid* from the PHP package and *format invalid* from the port. The verdict, fail, is
   the same. (`rule.card-expiration-date`, `rule.card-expiration-date.messages`)
9. **Tokens outside the list of section 3.4 are a format error.** The PHP package reads every token of
   PHP's date format. The port reads the listed tokens; a value checked against a format that uses
   another token (`U`, `c`, and the rest) fails with *format invalid*. (`rule.card-expiration-date`)
10. **Rules do not run on a null value.** Section 6.4: Go's framework, like the Rust framework, skips
    a rule for a null or blank value, where PHP runs it on null. The owner's `differences.json` lists
    the affected case (`validator-null-without-nullable-fails`), and a Go runner expects its `ports`
    value. (`rule.card-number`, `rule.card-cvc`, `rule.card-expiration-date`)
11. **Messages are English text, not untranslated keys.** Section 6.2. (`rule.messages.translation`)
12. **Custom brands are a validated value, not a subclass.** Section 5.4: the five configuration
    categories are errors from building the brand, not exceptions thrown by a base class.
    (`card.custom-implementation`, `card.marker-contract`, `card.pattern-property`)
13. **A card is an immutable validated value.** Section 5.3: a failed number leaves no card, and `0`
    is checked as a one-digit number rather than treated as no number.
    (`card.construct-and-state`)

All thirteen differences are shared with the Rust port, which records their cases in
`differences.json`; a Go runner expects the `ports` value for each case listed there. Go also preserves the
framework's NBSP-only blank-field behavior described in section 6.4. The runner records that case in
`testdata/go-overrides.json`.

## 8. Privacy and security

The package handles card numbers and security codes, which must never leak.

- **No card data in errors.** Difference 1. Every error type's text is fixed by its category. Tests show
  that the string form of every error, for inputs that include a valid card number, contains neither the
  number nor any four consecutive digits of it.
- **No card data retained.** The CVC rule holds a sibling path or the validated brand of an explicitly
  supplied number. A validated card holds just its brand and digit count. The package writes no logs.
- **String forms.** A validated card shows its brand and digit count under Go's normal and debug formats.
- **Old form input.** Laravel for Go flashes the request's input back to the session on a validation
  redirect (`web.Errors`) and on `Response.WithInput`, except password fields at any depth and the
  field paths listed in `web.Errors.DontFlash`. A path is a dot path such as `card_number`, `card.number`
  or `cards.*.cvc`. The default list is empty, so without configuration a failed card form redirects
  with the card number and CVC in the session's old input. An application that validates a card form
  must list both fields in `laravel.Options.Errors.DontFlash`. The application owns the submitted field
  paths. The integration test exercises a validation redirect with these exclusions.
- **Error responses.** A validation error returned as JSON lists each field's path and messages, never
  its value. The package adds nothing to it.
- **No network.** The package makes no network call.
- **Input size.** Built-in cards reject more than 19 digits before checksumming. Custom brands
  can opt into longer lengths. Their validation takes linear time and normalizes whitespace only
  after the configured length passes. The date reader stops at the first character it cannot place,
  and never scans a value twice.
- **Fuzzing.** The package is security sensitive. It has a fuzz target for each function that reads
  untrusted text: the card number reader, the CVC reader, the year and month readers and the date
  reader. Each asserts only what the function promises: it returns, it never panics, and its error text
  contains no digit run of four or more characters from the input.

The threat model is `design/threat-model.md`, written by the implementer from this section before the
first feature.

## 9. Fixtures

The fixtures are owned by the Rust port of the same package, `bowerbird-si/laravel-rust-credit-card`, in
its `conformance/fixtures` directory. This repository copies them with `scripts/kit parity sync` into
`testdata/conformance` and never edits or regenerates them. The Go tests read the copies.

**The contract is section 7 of the owner's `design/SPEC.md`**, at the commit `parity.toml` pins under
`[fixtures] source`. It is prose, written by the owner's spec writer, and the implementer may read it.
This section restates what a Go runner needs and what was checked against the synced files.

- Six group files, `brands.json`, `factory.json`, `cvc.json`, `expiration.json`, `rules.json` and `recognition.json`. Each
  is an object with `generated_by`, `group` and `cases`; the cases are a list. Together they hold 830
  cases at format version 1.
- `manifest.json` records provenance: the generator, PHP 8.5.12, and the packages
  `laravel-validation-rules/credit-card` 1.12.3, `laravel/framework` v13.45.0 and `nesbot/carbon` 3.15.2.
- `differences.json` is hand-maintained by the owner. It lists 42 intended differences: 37 name a case,
  5 describe a whole ability. For a listed case a port returns the `ports` value recorded there instead
  of `php`.
- `SOURCE` is written by `scripts/kit parity sync` and is not a fixture.
- A case has `id`, `ability` (one of the 42 ability ids of `parity.toml`), `op`, `input` and `php`.
  A failing Go test prints the `id`.
- A value is tagged: an object with `kind`, one of `string`, `int`, `float`, `bool`, `null` and `array`,
  and `value`.
- Where PHP raised, `php` has `ok` (or `valid`, `passes`) set to false and an `error` holding one of the
  categories of section 5.1.
- Frozen clocks: a case with `now` runs at that instant, `YYYY-MM-DD HH:MM:SS` UTC.
- Operations and their inputs, as the owner defines them: `brand_metadata` (`brand`);
  `factory_make` (`value`); `card_direct` (`brand`, `value`); `card_construct_state` (`brand`, `mode`);
  `card_custom` (`mode`); `card_cvc_direct` (`brand` or `card_number`, and `cvc`);
  `card_cvc_length` (`cvc`, optional `lengths`); `expiration_validate` (`year`, `month`, `now`);
  `expiration_validate_coerced` (the same, called in PHP coercive mode, where an integral float can be
  converted to text: the port accepts integers and rejects floats); `rule_direct` (`rule`, `value`, `now`);
  `rule_reuse` (`rule`, `values` as a list, `now`); `validator_make` (`data`, `rules`, `now`);
  `rule_constants` (no input: the nine keys).
- Rule specs in `validator_make`: a rule name with its argument, such as `card_number`; `card_cvc` with
  `card_number`; `card_expiration_year` with `month`; `card_expiration_month` with `year`;
  `card_expiration_date` with `format`. The framework rules `required` and `nullable` appear too.

The runner:

1. Reads every case of every group file, and `differences.json`.
2. Runs the Go function for the case's `op` and compares with `php`, or, for a case listed in
   `differences.json`, with its `ports` value.
3. Fails on an unknown ability id, an unsupported format version, an unknown operation, or a duplicate
   id.
4. Fails when a case listed in `differences.json` is not in the fixtures: the list and the fixtures come
   from the same commit and must agree.

`validator_make` is the end-to-end operation: it is the PHP framework running the rules on a whole form.
In Go it maps onto a form struct with a `Rules` method validated through the framework, and its
`errors` compare field by field with PHP's. Where Go's framework differs from PHP on which values reach
a rule (section 6.4), the case is listed in `differences.json`.

## 10. Log

- **Spec written by** the Go spec writer session (GIN-3294, T3 thread
  `mcp:0a586d12-3fae-43b8-aefd-16e5a8e903ca`, 4 December 2026). It read the PHP package's source and
  tests, ran the package on PHP 8.5 with Laravel 13.45.0, and wrote this document, `parity.toml`, the
  provenance texts and the follower setup. It wrote no Go implementation code. The scaffold's files
  were generated by the kit (package kit 0.2.6, commit `1f7f588764c914e6abf4422ffcd0aca848cf0b9d`).
  Its temporary clones of the PHP package were deleted. It also measured the Laravel for Go facts of
  section 6.4 on `go.laravel.com` v0.2.0 with throwaway test code that was not kept.
- **Fixtures** are written by the Rust spec writer session (GIN-3293), which owns them, at
  `bowerbird-si/laravel-rust-credit-card` commit `d5f3840e2d8893be10f17f2186dd672586966813`: 830
  cases, format version 1, and `differences.json` with 42 intended differences. The statuses and
  reasons of the 12 `diverged` rows in `parity.toml` are that owner's, so both ports' matrices agree.
  The spec writer read the owner's `design/SPEC.md` (the fixture contract of its section 7 and the
  default messages of its section 6.3) and the fixture files, never the PHP source again.
- **Implemented by:** the Go implementer session (GIN-3294, 4 December 2026), using this prose specification, the shared fixture outputs and Laravel for Go. It did not read the PHP package's source or tests.
- **Handover:** none.
