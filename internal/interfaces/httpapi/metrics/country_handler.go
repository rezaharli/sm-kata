package metrics

import "net/http"

type CountryMetrics struct {
	Country   string
	MinSalary int
	MaxSalary int
	AvgSalary int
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

func (h *CountryHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
