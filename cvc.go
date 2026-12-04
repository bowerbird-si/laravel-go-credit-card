package creditcard

import "slices"

// ValidCVC checks for three or four digits, like PHP's CVC length helper.
// For example, "012" is valid.
func ValidCVC(value any) bool { return ValidCVCLength(value, 3, 4) }

// ValidCVCLength checks against explicit lengths like PHP's isValidCvcLength.
// For example, ValidCVCLength("0123", 4) succeeds.
func ValidCVCLength(value any, lengths ...int) bool {
	s, ok := decimalText(value)
	if !ok || s == "" || !slices.Contains(lengths, len(s)) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// ValidCVCFor checks the CVC against a valid card, like PHP's CardCvc.
// For example, an American Express number requires a four-digit CVC.
func ValidCVCFor(number, cvc any) bool {
	card, err := Parse(number)
	return err == nil && card.Brand().ValidCVC(cvc)
}

// ValidCVC checks this PHP card model's CVC lengths, such as four for Amex.
func (b Brand) ValidCVC(value any) bool {
	return b.spec != nil && ValidCVCLength(value, b.spec.cvcLengths...)
}
