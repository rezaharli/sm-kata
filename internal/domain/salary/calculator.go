package salary

type TaxCalculator struct{}

func NewTaxCalculator() TaxCalculator {
	return TaxCalculator{}
}

func (TaxCalculator) TDSAmountMinor(country string, grossMinor int) int {
	switch country {
	case "India":
		return grossMinor * 10 / 100
	case "United States":
		return grossMinor * 12 / 100
	default:
		return 0
	}
}
