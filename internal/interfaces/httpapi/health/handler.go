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

type statusResponse struct {
	Status string `json:"status"`
}

func NewHandler(pinger DBPinger) *Handler {
	return &Handler{pinger: pinger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	if h.pinger != nil {
		if err := h.pinger.Ping(); err != nil {
			writeDBFail(w)
			return
		}
	}

	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	_ = httpapi.WriteSuccess(w, http.StatusOK, statusResponse{Status: "ok"})
}

func writeDBFail(w http.ResponseWriter) {
	_ = httpapi.WriteFail(w, http.StatusServiceUnavailable, "db_unavailable", "database ping failed", nil)
}
