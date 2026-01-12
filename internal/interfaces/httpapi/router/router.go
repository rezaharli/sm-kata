package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type EmployeeCreateHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type EmployeeGetHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type EmployeeListHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type EmployeeUpdateHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type EmployeeDeleteHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type SalaryCalculateHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type CountryMetricsHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type JobTitleMetricsHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type HealthHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

func New(employeeCreate EmployeeCreateHandler, employeeGet EmployeeGetHandler, employeeList EmployeeListHandler, employeeUpdate EmployeeUpdateHandler, employeeDelete EmployeeDeleteHandler, salaryCalculate SalaryCalculateHandler, countryMetrics CountryMetricsHandler, jobTitleMetrics JobTitleMetricsHandler, health HealthHandler) http.Handler {
	r := chi.NewRouter()
	if employeeCreate != nil {
		r.Post("/v1/employees", employeeCreate.ServeHTTP)
	}
	if employeeGet != nil {
		r.Get("/v1/employees/{id}", employeeGet.ServeHTTP)
	}
	if employeeList != nil {
		r.Get("/v1/employees", employeeList.ServeHTTP)
	}
	if employeeUpdate != nil {
		r.Put("/v1/employees/{id}", employeeUpdate.ServeHTTP)
	}
	if employeeDelete != nil {
		r.Delete("/v1/employees/{id}", employeeDelete.ServeHTTP)
	}
	if salaryCalculate != nil {
		r.Post("/v1/employees/{id}/salary/calculate", salaryCalculate.ServeHTTP)
	}
	if countryMetrics != nil {
		r.Get("/metrics/salary/country/{country}", countryMetrics.ServeHTTP)
	}
	if jobTitleMetrics != nil {
		r.Get("/metrics/salary/job-title/{jobTitle}", jobTitleMetrics.ServeHTTP)
	}
	if health != nil {
		r.Get("/healthz", health.ServeHTTP)
	}

	return r
}
