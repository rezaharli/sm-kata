package metrics

import "net/http"

type JobTitleRepo interface {
	JobTitleMetrics(jobTitle string) (JobTitleMetrics, bool, error)
}

type JobTitleHandler struct {
	repo JobTitleRepo
}

func NewJobTitleHandler(repo JobTitleRepo) *JobTitleHandler {
	return &JobTitleHandler{repo: repo}
}

func (h *JobTitleHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
