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

func New(employeeCreate EmployeeCreateHandler, employeeGet EmployeeGetHandler) http.Handler {
	r := chi.NewRouter()
	if employeeCreate != nil {
		r.Post("/v1/employees", employeeCreate.ServeHTTP)
	}
	if employeeGet != nil {
		r.Get("/v1/employees/{id}", employeeGet.ServeHTTP)
	}

	return r
}
