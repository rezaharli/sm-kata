package employee

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type DeleteStore interface {
	Delete(id int) (bool, error)
}

type DeleteHandler struct {
	store DeleteStore
}

func NewDeleteHandler(store DeleteStore) *DeleteHandler {
	return &DeleteHandler{store: store}
}

func (h *DeleteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, err := httpapi.ParsePositiveIntParam(chi.URLParam(r, "id"))
	if err != nil {
		_ = httpapi.WriteFail(w, http.StatusBadRequest, "validation_error", "invalid request", nil)
		return
	}

	deleted, err := h.store.Delete(id)
	if err != nil {
		_ = httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal server error occurred")
		return
	}
	if !deleted {
		_ = httpapi.WriteFail(w, http.StatusNotFound, "not_found", "employee not found", nil)
		return
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{"employee": nil})
}
