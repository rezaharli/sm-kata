package salary

import "testing"

func TestTaxCalculatorIndia(t *testing.T) {
	calc := NewTaxCalculator()

	deduction := calc.TDSAmountMinor("India", 100000)
	if deduction != 10000 {
		t.Fatalf("expected 10000, got %d", deduction)
	}
}

func TestTaxCalculatorUnitedStates(t *testing.T) {
	calc := NewTaxCalculator()

	deduction := calc.TDSAmountMinor("United States", 100000)
	if deduction != 12000 {
		t.Fatalf("expected 12000, got %d", deduction)
	}
}

func TestTaxCalculatorOtherCountry(t *testing.T) {
	calc := NewTaxCalculator()

	deduction := calc.TDSAmountMinor("Germany", 100000)
	if deduction != 0 {
		t.Fatalf("expected 0, got %d", deduction)
	}
}

func TestTaxCalculatorUsesIntegerMath(t *testing.T) {
	calc := NewTaxCalculator()

	deduction := calc.TDSAmountMinor("India", 99999)
	if deduction != 9999 {
		t.Fatalf("expected 9999, got %d", deduction)
	}
}
