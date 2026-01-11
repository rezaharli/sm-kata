package employee

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"incubyte-sm-kata-rezaharli/internal/application/employee"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type EmployeeResponse struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type GetStore interface {
	GetByID(id int) (EmployeeResponse, bool, error)
}

type ErrEmployeeNotFound struct {
	ID int
}

func (e ErrEmployeeNotFound) Error() string {
	return "employee not found"
}

type GetHandler struct {
	store GetStore
}

func NewGetHandler(store GetStore) *GetHandler {
	return &GetHandler{store: store}
}

func (h *GetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := httpapi.ParsePositiveIntParam(chi.URLParam(r, "id"))
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "invalid request", nil)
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

	response := map[string]interface{}{
		"employee": map[string]interface{}{
			"id":        emp.ID,
			"full_name": emp.FullName,
			"job_title": emp.JobTitle,
			"country":   emp.Country,
			"salary":    float64(emp.Salary) / 100,
		},
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, response)
}

var _ = employee.GetHandler{}
