package employee

import "net/http"

type DeleteStore interface {
	Delete(id int) (bool, error)
}

type DeleteHandler struct {
	store DeleteStore
}

func NewDeleteHandler(store DeleteStore) *DeleteHandler {
	return &DeleteHandler{store: store}
}

func (h *DeleteHandler) ServeHTTP(_ http.ResponseWriter, _ *http.Request) {
}
