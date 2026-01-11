package salary

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	domainSalary "incubyte-sm-kata-rezaharli/internal/domain/salary"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type EmployeeInfo struct {
	ID      int
	Country string
	Salary  int
}

type EmployeeLookup interface {
	GetByID(id int) (EmployeeInfo, bool, error)
}

type CalculateHandler struct {
	store      EmployeeLookup
	calculator domainSalary.TaxCalculator
}

func NewCalculateHandler(store EmployeeLookup) *CalculateHandler {
	return &CalculateHandler{store: store, calculator: domainSalary.NewTaxCalculator()}
}

func (h *CalculateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := httpapi.ParsePositiveIntParam(chi.URLParam(r, "id"))
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"id": {"must be greater than 0"}})
		return
	}

	emp, ok, err := h.store.GetByID(id)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}
	if !ok {
		_ = httpapi.WriteFail(w, http.StatusNotFound, "not_found", "employee not found", nil)
		return
	}

	deduction := h.calculator.TDSAmountMinor(emp.Country, emp.Salary)
	net := emp.Salary - deduction

	_ = httpapi.WriteSuccess(w, http.StatusOK, buildSalaryResponse(emp, deduction, net))
}

func buildSalaryResponse(emp EmployeeInfo, deduction int, net int) map[string]interface{} {
	return map[string]interface{}{
		"employee_id":  emp.ID,
		"country":      emp.Country,
		"gross_salary": float64(emp.Salary) / 100,
		"deductions": map[string]interface{}{
			"tds_rate":   tdsRateForCountry(emp.Country),
			"tds_amount": float64(deduction) / 100,
		},
		"net_salary": float64(net) / 100,
	}
}

func tdsRateForCountry(country string) int {
	switch country {
	case "India":
		return 10
	case "United States":
		return 12
	default:
		return 0
	}
}
