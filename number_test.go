package creditcard

import (
	"fmt"
	"strings"
	"testing"
)

func TestCardNumber(t *testing.T) {
	for _, tc := range []struct {
		input any
		want  Error
	}{
		{" 4111\t1111\v1111\f1111 ", ""}, {int64(4111111111111111), ""},
		{"4111111111111112", ErrChecksum}, {"411111111111", ErrLength},
		{"4111-1111-1111-1111", ErrCharacters}, {"1234567890123456", ErrCardNotFound},
		{true, ErrInvalidType}, {4111111111111111.0, ErrInvalidType},
	} {
		card, err := Parse(tc.input)
		if tc.want == "" && err != nil || tc.want != "" && err != tc.want {
			t.Fatalf("got %v, want %v", err, tc.want)
		}
		if tc.want == "" && card.Brand().Name() != "visa" {
			t.Fatal("expected Visa")
		}
	}
}

func TestCardPrivacy(t *testing.T) {
	const pan = "4111111111111111"
	card, err := Parse(pan)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
		if strings.Contains(fmt.Sprintf(format, card), pan) {
			t.Fatalf("card leaked with %s", format)
		}
	}
}

func TestCustomBrand(t *testing.T) {
	lengths := []int{16}
	cvcLengths := []int{3}
	brand, err := NewBrand(BrandSpec{
		Name: "demo", Funding: Debit, Pattern: "^77",
		Lengths: lengths, CVCLengths: cvcLengths, Checksum: NoChecksum,
	})
	if err != nil {
		t.Fatal(err)
	}
	lengths[0], cvcLengths[0] = 15, 4
	if card, err := brand.Parse("7700000000000000"); err != nil || card.Brand() != brand {
		t.Fatal("configured brand did not retain its validated definition")
	}
	if _, err := brand.Parse("7800000000000000"); err != ErrPattern {
		t.Fatalf("wrong prefix: %v", err)
	}
	if !brand.ValidCVC("012") || brand.ValidCVC("0123") {
		t.Fatal("CVC length configuration changed")
	}
}

func TestCustomBrandAllowsLongNumbersAndCodes(t *testing.T) {
	brand, err := NewBrand(BrandSpec{
		Name: "demo", Funding: Credit, Pattern: "^7[0-9]+$",
		Lengths: []int{20}, CVCLengths: []int{5}, Checksum: Luhn,
	})
	if err != nil {
		t.Fatal(err)
	}
	card, err := brand.Parse("7000 0000 0000 0000 0005")
	if err != nil || card.Brand() != brand || !brand.ValidCVC("01234") {
		t.Fatal("configured custom lengths should be accepted")
	}
}
