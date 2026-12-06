package creditcard_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-credit-card"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type cookbookCardInput struct {
	Number string `json:"number"`
	Code   string `json:"code"`
	Expiry string `json:"expiry"`
}

func (c *cookbookCardInput) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Number, rule.Required, creditcard.Number().
			MessageFor(creditcard.KeyChecksumInvalid, "Check the card digits.")),
		rule.Field(&c.Code, rule.Required, creditcard.CVCFrom("number").
			Message("Enter a valid security code.")),
		rule.Field(&c.Expiry, rule.Required, creditcard.ExpirationDate("m/y").
			MessageFor(creditcard.KeyExpirationDateFormatInvalid, "Use MM/YY.")),
	)
}

func TestCookbookDirectHelpersAndCustomBrand(t *testing.T) {
	brand, ok := creditcard.Detect("4111")
	if !ok || brand.DisplayName() != "Visa" {
		t.Fatalf("Detect(4111) = %v, %v", brand, ok)
	}

	card, err := creditcard.Parse("4111 0000 0000 0008")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !card.Brand().ValidCVC("012") {
		t.Fatalf("expected 012 to be valid Visa CVC")
	}

	visa, ok := creditcard.BrandNamed("visa")
	if !ok {
		t.Fatalf("BrandNamed(visa) missing")
	}
	if _, err := visa.Parse("4111 0000 0000 0008"); err != nil {
		t.Fatalf("visa.Parse failed: %v", err)
	}
	if _, err := visa.Parse("3782 8224 6310 005"); err == nil {
		t.Fatalf("expected Amex to fail visa.Parse")
	}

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
		t.Fatalf("NewBrand failed: %v", err)
	}
	fleetCard, err := fleet.Parse("9012 0000 0000 1234")
	if err != nil || !fleetCard.Brand().ValidCVC("999") {
		t.Fatalf("fleet parse/cvc failed: %v", err)
	}

	now := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	if !creditcard.ValidExpiration("2026", "12", now) || creditcard.ValidExpiration("2026", "11", now) {
		t.Fatalf("unexpected split expiration result")
	}
	if !creditcard.ValidExpirationDate("12/26", "m/y", now) || creditcard.ValidExpirationDate("01/70", "m/y", now) {
		t.Fatalf("unexpected formatted expiration result")
	}

	if _, err := creditcard.Parse("4111 0000 0000 0001"); !errors.Is(err, creditcard.ErrChecksum) {
		t.Fatalf("expected ErrChecksum, got %v", err)
	}
}

func TestCookbookNestedFormValidation(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{}).
		TravelTo(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC))

	payload := struct {
		Card cookbookCardInput `json:"card"`
	}{
		Card: cookbookCardInput{
			Number: "4111 0000 0000 0001",
			Code:   "12x",
			Expiry: "bad",
		},
	}

	errs, err := validation.Validate(client.Context(), &payload)
	if err != nil {
		t.Fatalf("unexpected validation err: %v", err)
	}
	if msgs := errs.Messages("card.number"); len(msgs) != 1 || msgs[0] != "Check the card digits." {
		t.Fatalf("card.number errors = %v", msgs)
	}
	if msgs := errs.Messages("card.code"); len(msgs) != 1 || msgs[0] != "Enter a valid security code." {
		t.Fatalf("card.code errors = %v", msgs)
	}
	if msgs := errs.Messages("card.expiry"); len(msgs) != 1 || msgs[0] != "Use MM/YY." {
		t.Fatalf("card.expiry errors = %v", msgs)
	}

	// Verify CVCFrom("number") reads the sibling Amex number (requires 4 digits, rejects 3):
	amexPayload := struct {
		Card cookbookCardInput `json:"card"`
	}{
		Card: cookbookCardInput{
			Number: "3782 8224 6310 005",
			Code:   "123",
			Expiry: "12/26",
		},
	}
	errs, err = validation.Validate(client.Context(), &amexPayload)
	if err != nil {
		t.Fatalf("unexpected validation err: %v", err)
	}
	if len(errs.Messages("card.number")) != 0 || len(errs.Messages("card.expiry")) != 0 {
		t.Fatalf("expected valid Amex number and expiry, got %v", errs)
	}
	if msgs := errs.Messages("card.code"); len(msgs) != 1 || msgs[0] != "Enter a valid security code." {
		t.Fatalf("expected Amex 3-digit CVC failure, got %v", msgs)
	}
}

func TestCookbookNestedDontFlashWildcards(t *testing.T) {
	type multiCardForm struct {
		Card  cookbookCardInput   `json:"card"`
		Cards []cookbookCardInput `json:"cards"`
		Label string              `json:"label"`
	}

	client := laraveltest.New(t, laravel.Options{
		Errors: web.Errors{
			DontFlash: []string{"card.number", "card.code", "cards.*.number", "cards.*.code"},
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Post("/checkout", func(r *web.Request) *web.Response {
				if _, err := r.Validate[multiCardForm](); err != nil {
					return web.Fail(err)
				}
				return web.NoContent()
			})
		}},
	}).TravelTo(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC))

	res := client.WithoutRedirects().From("/checkout").Post("/checkout", url.Values{
		"card[number]":     {"4111 0000 0000 0008"},
		"card[code]":       {"012"},
		"card[expiry]":     {"bad"},
		"cards[0][number]": {"4111 0000 0000 0008"},
		"cards[0][code]":   {"012"},
		"cards[0][expiry]": {"12/26"},
		"label":            {"primary"},
	})
	res.AssertRedirectBackWithErrors("card.expiry")
	old := res.Request.Session()
	for _, secret := range []string{"card.number", "card.code", "cards.0.number", "cards.0.code"} {
		if _, ok := old.OldInput(secret); ok {
			t.Errorf("%s was flashed to old input", secret)
		}
	}
	if got, ok := old.OldInput("label"); !ok || got != "primary" {
		t.Fatalf("expected non-sensitive label in old input, got %q (%v)", got, ok)
	}
}
