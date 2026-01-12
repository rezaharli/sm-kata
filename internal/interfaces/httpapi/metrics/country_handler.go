package metrics

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type CountryMetrics struct {
	Country   string
	MinSalary int64
	MaxSalary int64
	AvgSalary int64
}

type JobTitleMetrics struct {
	JobTitle  string
	AvgSalary int64
}

type CountryRepo interface {
	CountryMetrics(country string) (CountryMetrics, bool, error)
}

type CountryHandler struct {
	repo CountryRepo
}

func NewCountryHandler(repo CountryRepo) *CountryHandler {
	return &CountryHandler{repo: repo}
}

func (h *CountryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	country, err := parsePathValue(chi.URLParam(r, "country"), "country")
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"country": {"is required"}})
		return
	}

	metrics, ok, err := h.repo.CountryMetrics(country)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}
	if !ok {
		_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{})
		return
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"country":    metrics.Country,
		"min_salary": float64(metrics.MinSalary) / 100,
		"max_salary": float64(metrics.MaxSalary) / 100,
		"avg_salary": float64(metrics.AvgSalary) / 100,
	})
}

func parsePathValue(raw string, _ string) (string, error) {
	value, err := url.PathUnescape(raw)
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", http.ErrMissingFile
	}
	return value, nil
}
