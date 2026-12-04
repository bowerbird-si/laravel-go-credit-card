package creditcard

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type checkoutForm struct {
	CardNumber string `json:"card_number"`
	CVC        string `json:"cvc"`
	Year       string `json:"expiration_year"`
	Month      string `json:"expiration_month"`
	Name       string `json:"name"`
}

func (f *checkoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CardNumber, rule.Required, Number()),
		rule.Field(&f.CVC, rule.Required, CVC()),
		rule.Field(&f.Year, ExpirationYear()),
		rule.Field(&f.Month, ExpirationMonth()),
		rule.Field(&f.Name, rule.Required),
	)
}

func TestCheckoutDoesNotFlashCardFields(t *testing.T) {
	const number, cvc = "4111000000000008", "098"
	client := laraveltest.New(t, laravel.Options{
		Errors: web.Errors{DontFlash: []string{"card_number", "cvc"}},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Post("/checkout", func(r *web.Request) *web.Response {
				if _, err := r.Validate[checkoutForm](); err != nil {
					return web.Fail(err)
				}
				return web.NoContent()
			})
		}},
	})
	client.TravelTo(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	res := client.WithoutRedirects().From("/checkout").Post("/checkout", url.Values{
		"card_number": {number}, "cvc": {cvc}, "expiration_year": {"2026"}, "expiration_month": {"12"},
	})
	res.AssertRedirectBackWithErrors("name")
	old := res.Request.Session()
	for _, field := range []string{"card_number", "cvc"} {
		if _, ok := old.OldInput(field); ok {
			t.Errorf("%s was flashed to the session", field)
		}
	}
	if value, ok := old.OldInput("expiration_month"); !ok || value != "12" {
		t.Fatal("expected the non-sensitive control field in old input")
	}
}

func TestSiblingRulesAndClock(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{}).TravelTo(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	form := checkoutForm{CardNumber: "370000000000002", CVC: "0199", Year: "26", Month: "12", Name: "Test"}
	errs, err := validation.Validate(client.Context(), &form)
	if err != nil || len(errs) != 0 {
		t.Fatalf("valid form failed: %v, %v", err, errs)
	}
	client.TravelTo(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local))
	errs, err = validation.Validate(client.Context(), &form)
	if err != nil || len(errs) != 2 {
		t.Fatalf("expected two expiration failures: %v, %v", err, errs)
	}
}

func TestRuleMessagesAndPrivacy(t *testing.T) {
	const pan = "4111000000000009"
	base := Number()
	customized := base.MessageFor(KeyChecksumInvalid, KeyChecksumInvalid)
	field := validation.Field{Value: pan}
	for _, test := range []struct {
		rule Rule
		text string
	}{
		{base, "The :attribute is not a valid card number (checksum)."},
		{customized, KeyChecksumInvalid},
		{customized.Message("Try again."), "Try again."},
	} {
		err := test.rule.Validate(context.Background(), field)
		if err == nil || err.Error() != test.text {
			t.Errorf("wrong message: %v", err)
		}
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if strings.Contains(fmt.Sprintf(format, CVCFor(pan)), pan) {
			t.Errorf("CVC rule leaked with %s", format)
		}
	}
}

func TestZeroRuleFailsClosed(t *testing.T) {
	var zero Rule
	field := validation.Field{Value: "invalid", Present: true}
	if _, ok := zero.Validate(t.Context(), field).(*validation.Failure); !ok {
		t.Fatal("an unconfigured rule must fail validation")
	}
}
