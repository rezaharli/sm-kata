package salary

import "net/http"

type EmployeeInfo struct {
	ID      int
	Country string
	Salary  int
}

type EmployeeLookup interface {
	GetByID(id int) (EmployeeInfo, bool, error)
}

type CalculateHandler struct {
	store EmployeeLookup
}

func NewCalculateHandler(store EmployeeLookup) *CalculateHandler {
	return &CalculateHandler{store: store}
}

func (h *CalculateHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
