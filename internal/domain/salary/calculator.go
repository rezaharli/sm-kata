package salary

type TaxCalculator struct{}

func NewTaxCalculator() TaxCalculator {
	return TaxCalculator{}
}

func (TaxCalculator) TDSAmountMinor(_ string, _ int) int {
	return 0
}
