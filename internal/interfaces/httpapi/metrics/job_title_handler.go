package metrics

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type JobTitleRepo interface {
	JobTitleMetrics(jobTitle string) (JobTitleMetrics, bool, error)
}

type JobTitleHandler struct {
	repo JobTitleRepo
}

func NewJobTitleHandler(repo JobTitleRepo) *JobTitleHandler {
	return &JobTitleHandler{repo: repo}
}

func (h *JobTitleHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	jobTitle, err := parsePathValue(chi.URLParam(r, "jobTitle"), "job_title")
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "validation failed", map[string][]string{"job_title": {"is required"}})
		return
	}

	metrics, ok, err := h.repo.JobTitleMetrics(jobTitle)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}
	if !ok {
		_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{})
		return
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"job_title":  metrics.JobTitle,
		"avg_salary": float64(metrics.AvgSalary) / 100,
	})
}
