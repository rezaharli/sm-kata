package employee

import "net/http"

type ListStore interface {
	List() ([]EmployeeResponse, error)
}

type ListHandler struct {
	store ListStore
}

func NewListHandler(store ListStore) *ListHandler {
	return &ListHandler{store: store}
}

func (h *ListHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
