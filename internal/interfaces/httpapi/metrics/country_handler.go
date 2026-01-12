package metrics

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	domainMetrics "incubyte-sm-kata-rezaharli/internal/domain/metrics"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type CountryRepo interface {
	CountryMetrics(country string) (domainMetrics.CountryMetrics, bool, error)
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
		writeInternalError(w)
		return
	}
	if !ok {
		writeEmptySuccess(w)
		return
	}

	writeCountrySuccess(w, metrics)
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

func writeInternalError(w http.ResponseWriter) {
	_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
}

func writeEmptySuccess(w http.ResponseWriter) {
	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{})
}

func writeCountrySuccess(w http.ResponseWriter, metrics domainMetrics.CountryMetrics) {
	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"country":    metrics.Country,
		"min_salary": float64(metrics.MinSalary) / 100,
		"max_salary": float64(metrics.MaxSalary) / 100,
		"avg_salary": float64(metrics.AvgSalary) / 100,
	})
}

func writeJobTitleSuccess(w http.ResponseWriter, metrics domainMetrics.JobTitleMetrics) {
	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"job_title":  metrics.JobTitle,
		"avg_salary": float64(metrics.AvgSalary) / 100,
	})
}
