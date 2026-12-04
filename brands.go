package creditcard

import (
	"regexp"
	"slices"
)

// Funding is the PHP card model's debit or credit type.
type Funding string

const (
	// Debit identifies a PHP debit card product such as Maestro.
	Debit Funding = "debit"
	// Credit identifies a PHP credit card product such as Visa.
	Credit Funding = "credit"
)

// Checksum selects the PHP card model's checksum behavior.
type Checksum uint8

const (
	// Luhn requires the PHP card model's Luhn check.
	Luhn Checksum = iota + 1
	// NoChecksum skips Luhn, as PHP does for UnionPay.
	NoChecksum
)

// Brand is an immutable PHP card model definition. Look up Visa with BrandNamed("visa").
type Brand struct{ spec *brandData }

type brandData struct {
	name, display       string
	funding             Funding
	lengths, cvcLengths []int
	checksum            Checksum
	match               func(cardDigits) bool
}

// Name returns the PHP card model's short name, such as "visa".
func (b Brand) Name() string {
	if b.spec == nil {
		return ""
	}
	return b.spec.name
}

// DisplayName returns the PHP model's display name, such as "Visa".
func (b Brand) DisplayName() string {
	if b.spec == nil {
		return ""
	}
	return b.spec.display
}

// Funding returns the PHP model's product type, such as Credit.
func (b Brand) Funding() Funding {
	if b.spec == nil {
		return ""
	}
	return b.spec.funding
}

// String returns the PHP card model's display name.
func (b Brand) String() string { return b.DisplayName() }

// Parse validates a number against this PHP card model, for example Visa's
// length, Luhn checksum and prefix requirements.
func (b Brand) Parse(value any) (Card, error) {
	if b.spec == nil {
		return Card{}, ErrCardNotFound
	}
	pan, err := readPAN(value)
	if err != nil {
		return Card{}, err
	}
	return b.validate(pan, true)
}

// BrandNamed looks up a PHP card model by short name, for example "amex".
func BrandNamed(name string) (Brand, bool) {
	for i := range builtInBrands {
		if builtInBrands[i].name == name {
			return Brand{&builtInBrands[i]}, true
		}
	}
	return Brand{}, false
}

// Brands returns the PHP card models in recognition order, beginning with Dankort.
func Brands() []Brand {
	brands := make([]Brand, len(builtInBrands))
	for i := range builtInBrands {
		brands[i] = Brand{&builtInBrands[i]}
	}
	return brands
}

// BrandSpec describes a custom PHP-style card model. A Pattern such as
// ^77 lets the model match numbers beginning with 77.
type BrandSpec struct {
	Name, DisplayName   string
	Funding             Funding
	Pattern             string
	Lengths, CVCLengths []int
	Checksum            Checksum
}

// NewBrand checks a PHP-style custom card definition and returns an immutable brand.
func NewBrand(spec BrandSpec) (Brand, error) {
	if spec.Funding != Credit && spec.Funding != Debit {
		return Brand{}, ErrFunding
	}
	if spec.Name == "" {
		return Brand{}, ErrName
	}
	pattern, err := regexp.Compile(spec.Pattern)
	if spec.Pattern == "" || err != nil {
		return Brand{}, ErrPattern
	}
	if len(spec.Lengths) == 0 || !validLengths(spec.Lengths) {
		return Brand{}, ErrLength
	}
	if len(spec.CVCLengths) == 0 || !validLengths(spec.CVCLengths) {
		return Brand{}, ErrCVCConfig
	}
	if spec.Checksum != Luhn && spec.Checksum != NoChecksum {
		return Brand{}, ErrChecksum
	}
	display := spec.DisplayName
	if display == "" {
		display = spec.Name
	}
	return Brand{&brandData{
		name: spec.Name, display: display, funding: spec.Funding,
		lengths: slices.Clone(spec.Lengths), cvcLengths: slices.Clone(spec.CVCLengths), checksum: spec.Checksum,
		match: func(pan cardDigits) bool { return pattern.MatchString(pan.normalized()) },
	}}, nil
}

func validLengths(lengths []int) bool {
	for _, length := range lengths {
		if length < 1 {
			return false
		}
	}
	return true
}

func detect(pan cardDigits) Brand {
	for i := range builtInBrands {
		if builtInBrands[i].match(pan) {
			return Brand{&builtInBrands[i]}
		}
	}
	return Brand{}
}

type prefix struct{ first, last string }

func prefixes(values ...string) []prefix {
	ranges := make([]prefix, 0, len(values))
	for _, value := range values {
		ranges = append(ranges, prefix{value, value})
	}
	return ranges
}

func matches(pan cardDigits, ranges []prefix) bool {
	for _, r := range ranges {
		width := len(r.first)
		if pan.length < width {
			continue
		}
		first := string(pan.digits[:width])
		if first >= r.first && first <= r.last {
			return true
		}
	}
	return false
}

func prefixWithDigits(pan cardDigits, width int, ranges []prefix) bool {
	return pan.length >= width && (pan.firstInvalid == 0 || pan.firstInvalid > width) && matches(pan, ranges)
}

func model(name, display string, funding Funding, lengths []int, cvc int, checksum Checksum, ranges []prefix) brandData {
	return brandData{name, display, funding, lengths, []int{cvc}, checksum,
		func(pan cardDigits) bool { return matches(pan, ranges) }}
}

var builtInBrands = [...]brandData{
	model("dankort", "Dankort", Debit, []int{16}, 3, Luhn, prefixes("5019")),
	model("forbrugsforeningen", "Forbrugsforeningen", Debit, []int{16}, 3, Luhn, prefixes("600")),
	model("maestro", "Maestro", Debit, []int{12, 13, 14, 15, 16, 17, 18, 19}, 3, Luhn,
		prefixes("5018", "502", "503", "505", "56", "57", "58", "61", "639", "67", "68", "69")),
	model("visaelectron", "Visa Electron", Debit, []int{16, 17}, 3, Luhn,
		prefixes("4026", "417500", "4405", "4508", "4844", "4913", "4917")),
	model("elo", "Elo", Credit, []int{16}, 3, Luhn, eloPrefixes),
	{"amex", "American Express", Credit, []int{15, 16}, []int{4}, Luhn,
		func(pan cardDigits) bool { return prefixWithDigits(pan, 3, prefixes("34", "37")) }},
	{"dinersclub", "Diners Club International", Credit, []int{14}, []int{3}, Luhn,
		func(pan cardDigits) bool {
			return prefixWithDigits(pan, 4, []prefix{{"300", "305"}, {"360", "369"}, {"380", "389"}})
		}},
	model("discover", "Discover", Credit, []int{16}, 3, Luhn,
		append(prefixes("6011", "622126", "622925", "65"), prefix{"644", "649"})),
	{"jcb", "JCB", Credit, []int{16, 17, 18, 19}, []int{3}, Luhn,
		func(pan cardDigits) bool {
			return matches(pan, prefixes("2131", "1800")) || prefixWithDigits(pan, 5, prefixes("35"))
		}},
	{"hipercard", "Hipercard", Credit, []int{13, 16, 19}, []int{3}, Luhn,
		func(pan cardDigits) bool {
			return prefixWithDigits(pan, 16, prefixes("606282")) || prefixWithDigits(pan, 19, prefixes("3841"))
		}},
	model("mastercard", "Mastercard", Credit, []int{16}, 3, Luhn, []prefix{{"50", "55"}, {"2221", "2229"}, {"223", "229"}, {"23", "26"}, {"270", "271"}, {"2720", "2720"}}),
	{"unionpay", "Union Pay", Credit, []int{16, 17, 18, 19}, []int{3}, NoChecksum,
		func(pan cardDigits) bool {
			return matches(pan, prefixes("62")) && !matches(pan, prefixes("622126", "622925"))
		}},
	model("visa", "Visa", Credit, []int{13, 16}, 3, Luhn, prefixes("4")),
	model("mir", "Mir", Credit, []int{16}, 3, Luhn, prefixes("220")),
	{"troy", "Troy", Credit, []int{16}, []int{3}, Luhn,
		func(pan cardDigits) bool {
			return matches(pan, prefixes("9")) && !matches(pan, prefixes("979200", "979289"))
		}},
}

// Recognition ranges established by the synthetic Elo fixture boundaries
// from laravel-validation-rules/credit-card 1.12.3 (Apache-2.0 observations).
var eloPrefixes = []prefix{
	{"401178", "401179"}, {"431274", "431274"}, {"438935", "438935"}, {"451416", "451416"},
	{"457393", "457393"}, {"457631", "457632"}, {"504175", "504175"}, {"506699", "506778"},
	{"509000", "509999"}, {"627780", "627780"}, {"636297", "636297"}, {"636368", "636368"},
	{"650031", "650033"}, {"650035", "650051"}, {"650405", "650439"}, {"650480", "650538"},
	{"650541", "650598"}, {"650700", "650718"}, {"650720", "650727"}, {"650901", "650920"},
	{"651652", "651679"}, {"655000", "655019"}, {"655021", "655058"},
}
