# Cookbook

Tested Go recipes for live UI brand detection, strict submission parsing, required brands, custom `BrandSpec` rules, expiration dates and checkouts.

Runnable versions of these recipes are verified by `go test ./...` in `cookbook_test.go` (the README quick start is in `example_test.go`). Snippets assume imports from [Getting started](getting-started.md) plus `errors`, `time` and `go.laravel.com/web`.

## Separate live UI brand detection from submission parsing

Use `creditcard.Detect` while typing to pick a brand icon without requiring a full valid Luhn checksum yet, then validate the submitted value with `creditcard.Parse` and `brand.ValidCVC`:

```go
// Partial typing: Detect identifies Visa without requiring length or Luhn.
if brand, ok := creditcard.Detect("4111"); ok {
	_ = brand.DisplayName() // "Visa"
}

// On submit: Parse verifies full length and Luhn checksum.
card, err := creditcard.Parse("4111 0000 0000 0008")
if err != nil {
	return err
}
if !card.Brand().ValidCVC("012") {
	return errors.New("invalid security code")
}
```

Never accept a card based on `Detect` alone.

## Require a specific brand with `BrandNamed`

Look up a built-in brand by its exact lowercase name and call `brand.Parse` to reject other issuers:

```go
visa, ok := creditcard.BrandNamed("visa")
if !ok {
	return errors.New("unknown brand")
}

card, err := visa.Parse("4111 0000 0000 0008")
if err != nil {
	return err
}
_ = card.Brand() // Visa

// A valid Amex number fails Visa's check:
if _, err := visa.Parse("3782 8224 6310 005"); err == nil {
	return errors.New("expected non-Visa card to fail")
}
```

## Validate a custom `BrandSpec` and its CVC

Define a private-label card with an anchored prefix regexp, explicit funding and checksum mode, and check numbers and CVCs directly on the returned `Brand`:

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
if err != nil {
	return err
}
if !card.Brand().ValidCVC("999") {
	return errors.New("invalid fleet CVC")
}
```

## Test month-boundary expiration logic with a fixed clock

Pass an explicit `time.Time` to `ValidExpiration` and `ValidExpirationDate` so tests never depend on wall-clock time:

```go
now := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)

// The expiration month itself is valid; the previous month is expired:
_ = creditcard.ValidExpiration("2026", "12", now)  // true
_ = creditcard.ValidExpiration("2026", "11", now)  // false

// Formatted m/y uses PHP's 00–69 -> 2000–2069, 70–99 -> 1970–1999 pivot:
_ = creditcard.ValidExpirationDate("12/26", "m/y", now)  // true
_ = creditcard.ValidExpirationDate("01/70", "m/y", now)  // false (1970)
```

## Nested Laravel checkout form with `CVCFrom`, `MessageFor` and `DontFlash`

Validate a nested card form using custom field names (`CVCFrom`, `ExpirationYearFrom`, `ExpirationMonthFrom`), per-key message overrides (`MessageFor`) and wildcard old-input exclusions in `web.Errors{DontFlash: ...}`:

```go
type CardInput struct {
	Number string `json:"number"`
	Code   string `json:"code"`
	Expiry string `json:"expiry"`
}

type CheckoutPayload struct {
	Card CardInput `json:"card"`
}

func (c *CardInput) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Number, rule.Required, creditcard.Number().
			MessageFor(creditcard.KeyChecksumInvalid, "Check the card digits.")),
		rule.Field(&c.Code, rule.Required, creditcard.CVCFrom("number").
			Message("Enter a valid security code.")),
		rule.Field(&c.Expiry, rule.Required, creditcard.ExpirationDate("m/y").
			MessageFor(creditcard.KeyExpirationDateFormatInvalid, "Use MM/YY.")),
	)
}
```

In `laravel.Options`, exclude both single and wildcard nested card paths from flashed old input:

```go
laravel.Options{
	Errors: web.Errors{
		DontFlash: []string{"card.number", "card.code", "cards.*.number", "cards.*.code"},
	},
}
```

Always combine card rules with `rule.Required` for mandatory fields, because Laravel for Go skips non-implicit rules on missing, null or blank values.

## Next steps

- Review all 15 built-in brands and `BrandSpec` constraints in [Brands and direct API](brands-and-specs.md).
- Look up error constants and common pitfalls in [Troubleshooting](troubleshooting.md).
