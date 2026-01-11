package employee

import (
	"net/http"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type ListStore interface {
	List() ([]EmployeeResponse, error)
}

type ListHandler struct {
	store ListStore
}

func NewListHandler(store ListStore) *ListHandler {
	return &ListHandler{store: store}
}

func (h *ListHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	emps, err := h.store.List()
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"employees": toEmployeePayloads(emps),
	})
}

func toEmployeePayloads(emps []EmployeeResponse) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, len(emps))
	for _, emp := range emps {
		items = append(items, map[string]interface{}{
			"id":        emp.ID,
			"full_name": emp.FullName,
			"job_title": emp.JobTitle,
			"country":   emp.Country,
			"salary":    float64(emp.Salary) / 100,
		})
	}
	return items
}
