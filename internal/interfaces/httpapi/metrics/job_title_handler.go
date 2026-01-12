package metrics

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	domainMetrics "incubyte-sm-kata-rezaharli/internal/domain/metrics"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type JobTitleRepo interface {
	JobTitleMetrics(jobTitle string) (domainMetrics.JobTitleMetrics, bool, error)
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
		writeInternalError(w)
		return
	}
	if !ok {
		writeEmptySuccess(w)
		return
	}

	writeJobTitleSuccess(w, metrics)
}
