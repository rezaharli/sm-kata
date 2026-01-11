package employee

import (
	"net/http"
)

type CreateEmployee struct {
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type CreateStore interface {
	Create(employee CreateEmployee) (int, error)
}

type CreateHandler struct {
	store CreateStore
}

func NewCreateHandler(store CreateStore) *CreateHandler {
	return &CreateHandler{store: store}
}

func (h *CreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
}
