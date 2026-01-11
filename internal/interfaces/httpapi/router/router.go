package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type EmployeeCreateHandler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

func New(employeeCreate EmployeeCreateHandler) http.Handler {
	r := chi.NewRouter()
	if employeeCreate != nil {
		r.Post("/v1/employees", employeeCreate.ServeHTTP)
	}

	return r
}
