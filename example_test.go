package creditcard_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-credit-card"
)

// The README quick start. CI runs this example.
func Example() {
	card, err := creditcard.Parse("4111 0000 0000 0008")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(card.Brand(), card.Brand().Funding(), card)
	// Output: Visa credit Visa card, 16 digits
}
