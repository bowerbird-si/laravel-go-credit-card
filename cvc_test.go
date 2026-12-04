package creditcard

import "testing"

func TestCVC(t *testing.T) {
	if !ValidCVC("012") || !ValidCVC(9012) || ValidCVC("012\n") || ValidCVC(12) {
		t.Fatal("default CVC shape")
	}
	if !ValidCVCLength("12345", 5) || ValidCVCLength("123") {
		t.Fatal("explicit lengths")
	}
	if !ValidCVCFor("370000000000002", "0123") || ValidCVCFor("370000000000002", "012") ||
		ValidCVCFor("370000000000003", "0123") {
		t.Fatal("CVC must match a valid card's brand")
	}
}
