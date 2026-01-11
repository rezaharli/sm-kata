package employee

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"incubyte-sm-kata-rezaharli/internal/domain/employee"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type CreateEmployee struct {
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type createRequest struct {
	FullName string      `json:"full_name"`
	JobTitle string      `json:"job_title"`
	Country  string      `json:"country"`
	Salary   json.Number `json:"salary"`
}

type CreateStore interface {
	Create(employee CreateEmployee) (int, error)
}

func parseMoneyMinor(value json.Number) (int, error) {
	raw := strings.TrimSpace(value.String())
	if raw == "" {
		return 0, errors.New("invalid money")
	}

	if strings.HasPrefix(raw, "-") {
		return 0, errors.New("invalid money")
	}

	parts := strings.SplitN(raw, ".", 2)
	whole := parts[0]
	if whole == "" {
		whole = "0"
	}
	if len(parts) == 2 && len(parts[1]) > 2 {
		return 0, errors.New("invalid money")
	}

	minor := whole + "00"
	if len(parts) == 2 {
		fraction := parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
		minor = whole + fraction
	}

	amount, err := strconv.Atoi(minor)
	if err != nil {
		return 0, errors.New("invalid money")
	}
	return amount, nil
}

func salaryMinorToMajor(value json.Number) (float64, error) {
	amount, err := parseMoneyMinor(value)
	if err != nil {
		return 0, err
	}
	return float64(amount) / 100, nil
}

type CreateHandler struct {
	store CreateStore
}

func NewCreateHandler(store CreateStore) *CreateHandler {
	return &CreateHandler{store: store}
}

func (h *CreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload createRequest
	if err := httpapi.DecodeJSONBody(w, r, &payload); err != nil {
		return
	}

	salaryRaw := strings.TrimSpace(payload.Salary.String())
	if salaryRaw == "" {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"salary": {"is required"}})
		return
	}
	if strings.HasPrefix(salaryRaw, "-") {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"salary": {"must be greater than 0"}})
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

	id, err := h.store.Create(CreateEmployee{
		FullName: validated.FullName,
		JobTitle: validated.JobTitle,
		Country:  validated.Country,
		Salary:   salaryMinor,
	})
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}

	salaryMajor, err := salaryMinorToMajor(payload.Salary)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}

	response := map[string]interface{}{
		"employee": map[string]interface{}{
			"id":        id,
			"full_name": payload.FullName,
			"job_title": payload.JobTitle,
			"country":   payload.Country,
			"salary":    salaryMajor,
		},
	}

	_ = httpapi.WriteSuccess(w, http.StatusCreated, response)
}
