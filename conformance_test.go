package creditcard

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type result map[string]any

type fixtureCase struct {
	ID, Ability, Op string
	Input, PHP      json.RawMessage
}

type fixtureValue struct {
	Kind  string
	Value json.RawMessage
}

func (v fixtureValue) value(t *testing.T) any {
	t.Helper()
	switch v.Kind {
	case "", "null":
		return nil
	case "string":
		return decodeFixture[string](t, v.Value)
	case "int":
		return decodeFixture[int64](t, v.Value)
	case "float":
		return decodeFixture[float64](t, v.Value)
	case "bool":
		return decodeFixture[bool](t, v.Value)
	case "array":
		items := decodeFixture[[]fixtureValue](t, v.Value)
		values := make([]any, len(items))
		for i, item := range items {
			values[i] = item.value(t)
		}
		return values
	default:
		t.Fatalf("unknown fixture value kind %q", v.Kind)
		return nil
	}
}

type fixtureRule struct {
	Rule, Format string
	CardNumber   fixtureValue `json:"card_number"`
	Year, Month  fixtureValue
}

type fixtureInput struct {
	Brand, Mode, Now                         string
	Value, CVC, Year, Month, Initial, Second fixtureValue
	CardNumber                               fixtureValue `json:"card_number"`
	Values                                   []fixtureValue
	Lengths                                  *[]int
	Rule                                     fixtureRule
	Rules                                    map[string][]fixtureRule
	Data                                     json.RawMessage
}

func loadFixture[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatal(err)
	}
	return decodeFixture[T](t, raw)
}

func decodeFixture[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestConformance(t *testing.T) {
	manifest := loadFixture[struct {
		Version int `json:"format_version"`
		Count   int `json:"case_count"`
	}](t, "manifest.json")
	differences := loadFixture[struct {
		Version     int `json:"format_version"`
		Differences []struct {
			Case, File, Ability string
			PHP, Ports          json.RawMessage
		}
	}](t, "differences.json")
	if manifest.Version != 1 || differences.Version != 1 {
		t.Fatal("unsupported fixture format")
	}
	matrix, err := os.ReadFile("parity.toml")
	if err != nil {
		t.Fatal(err)
	}
	abilities := make(map[string]bool)
	for _, row := range regexp.MustCompile(`(?m)^id = "([^"]+)"$`).FindAllSubmatch(matrix, -1) {
		abilities[string(row[1])] = true
	}
	overrides := make(map[string]struct {
		File, Ability string
		PHP, Ports    json.RawMessage
	})
	for _, d := range differences.Differences {
		if !abilities[d.Ability] {
			t.Fatalf("unknown difference ability %s", d.Ability)
		}
		if d.Case == "" {
			continue
		}
		if _, ok := overrides[d.Case]; ok {
			t.Fatalf("duplicate difference %s", d.Case)
		}
		overrides[d.Case] = struct {
			File, Ability string
			PHP, Ports    json.RawMessage
		}{d.File, d.Ability, d.PHP, d.Ports}
	}
	goOverrideBytes, err := os.ReadFile(filepath.Join("testdata", "go-overrides.json"))
	if err != nil {
		t.Fatal(err)
	}
	goOverrides := decodeFixture[map[string]struct {
		Ports  json.RawMessage
		Reason string
	}](t, goOverrideBytes)
	seen := make(map[string]bool)
	client := laraveltest.New(t, laravel.Options{})
	for _, file := range []string{"brands.json", "factory.json", "cvc.json", "expiration.json", "rules.json", "recognition.json"} {
		group := loadFixture[struct{ Cases []fixtureCase }](t, file)
		for _, c := range group.Cases {
			if seen[c.ID] || !abilities[c.Ability] {
				t.Fatalf("duplicate id or unknown ability: %s (%s)", c.ID, c.Ability)
			}
			seen[c.ID] = true
			want := c.PHP
			if d, ok := overrides[c.ID]; ok {
				if d.File != file || d.Ability != c.Ability {
					t.Fatalf("difference metadata disagrees for %s", c.ID)
				}
				compareFixture(t, decodeFixture[any](t, c.PHP), d.PHP)
				want = d.Ports
				delete(overrides, c.ID)
			}
			if d, ok := goOverrides[c.ID]; ok {
				if d.Reason == "" || reflect.DeepEqual(fixtureOutcome(t, want), fixtureOutcome(t, d.Ports)) {
					t.Fatalf("stale or undocumented Go override for %s", c.ID)
				}
				want = d.Ports
				delete(goOverrides, c.ID)
			}
			t.Run(c.Ability+"/"+c.ID, func(t *testing.T) {
				var in fixtureInput
				if c.Op != "rule_constants" {
					in = decodeFixture[fixtureInput](t, c.Input)
				}
				var now time.Time
				if in.Now != "" {
					now, err = time.Parse(time.DateTime, in.Now)
					if err != nil {
						t.Fatal(err)
					}
					// TravelTo presents the time in the host location. Preserve the
					// fixture's calendar fields when exercising the application clock.
					client.TravelTo(time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.Local))
				}
				got := runFixture(t, client.Context(), c.Op, in, now)
				if c.Op == "brand_metadata" {
					expected := decodeFixture[result](t, want)
					delete(expected, "implements_contract")
					delete(expected, "pattern_is_public_static")
					want, err = json.Marshal(expected)
					if err != nil {
						t.Fatal(err)
					}
				}
				compareFixture(t, got, want)
			})
		}
	}
	if len(seen) != manifest.Count || len(overrides) != 0 || len(goOverrides) != 0 {
		t.Fatalf("ran %d cases (expected %d) with %d unmatched differences and %d unmatched Go overrides", len(seen), manifest.Count, len(overrides), len(goOverrides))
	}
}

func compareFixture(t *testing.T, got any, want json.RawMessage) {
	t.Helper()
	actual, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fixtureOutcome(t, actual), fixtureOutcome(t, want)) {
		t.Errorf("got %s, want %s", actual, want)
	}
}

// PHP serializes an empty error bag as [], whereas the ports use {}.
func fixtureOutcome(t *testing.T, data json.RawMessage) any {
	t.Helper()
	value := decodeFixture[any](t, data)
	if fields, ok := value.(map[string]any); ok {
		if errors, ok := fields["errors"].([]any); ok && len(errors) == 0 {
			fields["errors"] = map[string]any{}
		}
	}
	return value
}

func fixtureBrand(t *testing.T, name string) Brand {
	t.Helper()
	brand, ok := BrandNamed(name)
	if !ok {
		t.Fatalf("unknown brand %q", name)
	}
	return brand
}

func brandMetadata(brand Brand) result {
	return result{"name": brand.Name(), "brand": brand.DisplayName(), "type": brand.Funding()}
}

func checkedCard(card Card, err error) result {
	if err != nil {
		return result{"ok": false, "error": err}
	}
	data := brandMetadata(card.Brand())
	data["ok"] = true
	return data
}

func runFixture(t *testing.T, ctx context.Context, op string, in fixtureInput, now time.Time) any {
	t.Helper()
	switch op {
	case "brand_metadata":
		return brandMetadata(fixtureBrand(t, in.Brand))
	case "factory_make":
		return checkedCard(Parse(in.Value.value(t)))
	case "card_direct":
		return checkedCard(fixtureBrand(t, in.Brand).Parse(in.Value.value(t)))
	case "card_construct_state":
		return cardState(t, in)
	case "card_custom":
		return customBrandFixture(t, in.Mode)
	case "card_cvc_length":
		if in.Lengths == nil {
			return result{"valid": ValidCVC(in.CVC.value(t))}
		}
		return result{"valid": ValidCVCLength(in.CVC.value(t), *in.Lengths...)}
	case "card_cvc_direct":
		if in.Brand == "" {
			return result{"valid": ValidCVCFor(in.CardNumber.value(t), in.CVC.value(t))}
		}
		return result{"valid": fixtureBrand(t, in.Brand).ValidCVC(in.CVC.value(t))}
	case "expiration_validate", "expiration_validate_coerced":
		return result{"valid": ValidExpiration(in.Year.value(t), in.Month.value(t), now)}
	case "rule_direct":
		return directRule(t, ctx, makeFixtureRule(t, in.Rule), in.Value.value(t))
	case "rule_reuse":
		r := makeFixtureRule(t, in.Rule)
		steps := make([]result, 0, len(in.Values))
		for _, value := range in.Values {
			steps = append(steps, directRule(t, ctx, r, value.value(t)))
		}
		return result{"steps": steps}
	case "validator_make":
		return validatorFixture(t, ctx, in)
	case "rule_constants":
		return result{
			"CardNumber::MSG_CARD_INVALID":                                KeyCardInvalid,
			"CardNumber::MSG_CARD_PATTER_INVALID":                         KeyPatternInvalid,
			"CardNumber::MSG_CARD_LENGTH_INVALID":                         KeyLengthInvalid,
			"CardNumber::MSG_CARD_CHECKSUM_INVALID":                       KeyChecksumInvalid,
			"CardCvc::MSG_CARD_CVC_INVALID":                               KeyCVCInvalid,
			"CardExpirationYear::MSG_CARD_EXPIRATION_YEAR_INVALID":        KeyExpirationYearInvalid,
			"CardExpirationMonth::MSG_CARD_EXPIRATION_MONTH_INVALID":      KeyExpirationMonthInvalid,
			"CardExpirationDate::MSG_CARD_EXPIRATION_DATE_INVALID":        KeyExpirationDateInvalid,
			"CardExpirationDate::MSG_CARD_EXPIRATION_DATE_FORMAT_INVALID": KeyExpirationDateFormatInvalid,
		}
	default:
		t.Fatalf("unknown operation %q", op)
		return nil
	}
}

func cardState(t *testing.T, in fixtureInput) any {
	brand := fixtureBrand(t, in.Brand)
	switch in.Mode {
	case "empty":
		var card Card
		if card.Brand().spec != nil {
			t.Fatal("zero card has a brand")
		}
		return nil
	case "construct_arg":
		_, err := brand.Parse(in.Value.value(t))
		if err != nil {
			return result{"construct_ok": false, "error": err}
		}
		return result{"construct_ok": true, "is_valid_after": true}
	case "failed_pattern_retains_state":
		initial, err := brand.Parse(in.Initial.value(t))
		if err != nil {
			t.Fatal(err)
		}
		second, err := brand.Parse(in.Second.value(t))
		if second.Brand().spec != nil {
			t.Fatal("failed validation retained a brand")
		}
		return result{"second_error": err, "is_valid_after": initial.Brand() == brand}
	default:
		t.Fatalf("unknown construction mode %q", in.Mode)
		return nil
	}
}

func customBrandFixture(t *testing.T, mode string) result {
	spec := BrandSpec{Name: "demo", Funding: Credit, Pattern: "^77", Lengths: []int{16}, CVCLengths: []int{3}, Checksum: Luhn}
	switch mode {
	case "missing_type":
		spec.Funding = ""
	case "bad_type":
		spec.Funding = "other"
	case "missing_name", "name_not_string":
		spec.Name = ""
	case "missing_pattern", "pattern_not_string":
		spec.Pattern = ""
	case "missing_number_lengths":
		spec.Lengths = nil
	case "missing_cvc_lengths":
		spec.CVCLengths = nil
	case "missing_checksum_flag":
		spec.Checksum = 0
	case "valid_debit":
		spec.Funding = Debit
	case "valid_credit", "display_brand_absent":
	default:
		t.Fatalf("unknown custom brand mode %q", mode)
	}
	brand, err := NewBrand(spec)
	if err != nil {
		return result{"ok": false, "error": err}
	}
	if brand.DisplayName() != spec.Name {
		t.Fatal("custom brand name fallback missing")
	}
	return result{"ok": true, "name": brand.Name(), "type": brand.Funding(), "brand": nil}
}

func makeFixtureRule(t *testing.T, spec fixtureRule) validation.Rule {
	t.Helper()
	var r Rule
	switch spec.Rule {
	case "card_number":
		r = Number()
	case "card_cvc":
		r = CVCFor(spec.CardNumber.value(t))
	case "card_expiration_year":
		r = ExpirationYearFor(spec.Month.value(t))
	case "card_expiration_month":
		r = ExpirationMonthFor(spec.Year.value(t))
	case "card_expiration_date":
		r = ExpirationDate(spec.Format)
	case "required":
		return rule.Required.Message("validation.required")
	case "nullable":
		// Laravel for Go's non-implicit rules already skip null.
		return rule.Func(func(context.Context, validation.Field) error { return nil })
	default:
		t.Fatalf("unknown rule %q", spec.Rule)
	}
	for key := range defaultMessages {
		r = r.MessageFor(key, key)
	}
	return r
}

func directRule(t *testing.T, ctx context.Context, r validation.Rule, value any) result {
	t.Helper()
	err := r.Validate(ctx, validation.Field{Value: value, Present: true})
	if err == nil {
		return result{"passes": true, "message": nil}
	}
	failure, ok := err.(*validation.Failure)
	if !ok {
		t.Fatalf("unexpected error type %T", err)
	}
	return result{"passes": false, "message": failure.Message}
}

type conformanceForm struct {
	CardNumber any `json:"card_number"`
	CVC        any `json:"cvc"`
	Year       any `json:"expiration_year"`
	Month      any `json:"expiration_month"`
	Date       any `json:"expiration_date"`
	A          any `json:"a"`
	B          any `json:"b"`
	fields     []validation.FieldRules
}

func (f *conformanceForm) Rules() validation.Rules { return validation.For(f, f.fields...) }

func validatorFixture(t *testing.T, ctx context.Context, in fixtureInput) result {
	t.Helper()
	var form conformanceForm
	pointers := map[string]*any{"card_number": &form.CardNumber, "cvc": &form.CVC, "expiration_year": &form.Year,
		"expiration_month": &form.Month, "expiration_date": &form.Date, "a": &form.A, "b": &form.B}
	for field, list := range in.Rules {
		ptr, ok := pointers[field]
		if !ok {
			t.Fatalf("unknown form field %q", field)
		}
		var rules []validation.Rule
		for _, spec := range list {
			rules = append(rules, makeFixtureRule(t, spec))
		}
		form.fields = append(form.fields, rule.Field(ptr, rules...))
	}
	data := make(map[string]any)
	if strings.TrimSpace(string(in.Data)) != "[]" {
		for field, value := range decodeFixture[map[string]fixtureValue](t, in.Data) {
			data[field] = value.value(t)
		}
	}
	fields, err := (validation.Validator{}).Validate(ctx, validation.Input{Target: &form, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) == 0 {
		return result{"passes": true, "errors": result{}}
	}
	errors := make(map[string][]string, len(fields))
	for _, field := range fields {
		errors[field.Field] = field.Messages
	}
	return result{"passes": false, "errors": errors}
}
