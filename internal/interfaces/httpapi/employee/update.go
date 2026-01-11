package employee

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"incubyte-sm-kata-rezaharli/internal/domain/employee"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type updateRequest struct {
	FullName string      `json:"full_name"`
	JobTitle string      `json:"job_title"`
	Country  string      `json:"country"`
	Salary   json.Number `json:"salary"`
}

type UpdateStore interface {
	Update(id int, emp EmployeeResponse) (bool, error)
}

type UpdateHandler struct {
	store UpdateStore
}

func NewUpdateHandler(store UpdateStore) *UpdateHandler {
	return &UpdateHandler{store: store}
}

func (h *UpdateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := httpapi.ParsePositiveIntParam(chi.URLParam(r, "id"))
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "invalid request", nil)
		return
	}

	var payload updateRequest
	if err := httpapi.DecodeJSONBody(w, r, &payload); err != nil {
		return
	}

	if strings.TrimSpace(payload.Salary.String()) == "" {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"salary": {"is required"}})
		return
	}

	salaryMinor, err := parseMoneyMinor(payload.Salary)
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "invalid request body", nil)
		return
	}

	validated, fields := employee.ValidateFields(payload.FullName, payload.JobTitle, payload.Country, salaryMinor)
	if len(fields) > 0 {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", fields)
		return
	}

	updated, err := h.store.Update(id, EmployeeResponse{
		ID:       id,
		FullName: validated.FullName,
		JobTitle: validated.JobTitle,
		Country:  validated.Country,
		Salary:   salaryMinor,
	})
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}
	if !updated {
		_ = httpapi.WriteFail(w, http.StatusNotFound, "not_found", "employee not found", nil)
		return
	}

	salaryMajor, err := salaryMinorToMajor(payload.Salary)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"employee": map[string]interface{}{
			"id":        id,
			"full_name": validated.FullName,
			"job_title": validated.JobTitle,
			"country":   validated.Country,
			"salary":    salaryMajor,
		},
	})
}
