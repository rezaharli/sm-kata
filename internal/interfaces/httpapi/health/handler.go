package health

import (
	"net/http"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type DBPinger interface {
	Ping() error
}

type Handler struct {
	pinger DBPinger
}

func NewHandler(pinger DBPinger) *Handler {
	return &Handler{pinger: pinger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	if h.pinger != nil {
		if err := h.pinger.Ping(); err != nil {
			_ = httpapi.WriteFail(w, http.StatusServiceUnavailable, "db_unavailable", "database ping failed", nil)
			return
		}
	}

	_ = httpapi.WriteSuccess(w, http.StatusOK, map[string]interface{}{"status": "ok"})
}
