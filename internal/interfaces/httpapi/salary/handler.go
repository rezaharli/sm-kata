package salary

import (
	"net/http"

	"github.com/go-chi/chi/v5"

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
	store EmployeeLookup
}

func NewCalculateHandler(store EmployeeLookup) *CalculateHandler {
	return &CalculateHandler{store: store}
}

func (h *CalculateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, err := httpapi.ParsePositiveIntParam(chi.URLParam(r, "id"))
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"id": {"must be greater than 0"}})
		return
	}
}
