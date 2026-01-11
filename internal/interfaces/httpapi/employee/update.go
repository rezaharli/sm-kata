package employee

import "net/http"

type UpdateStore interface {
	Update(id int, emp EmployeeResponse) (bool, error)
}

type UpdateHandler struct {
	store UpdateStore
}

func NewUpdateHandler(store UpdateStore) *UpdateHandler {
	return &UpdateHandler{store: store}
}

func (h *UpdateHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
