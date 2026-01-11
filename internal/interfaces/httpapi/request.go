package httpapi

import (
	"encoding/json"
	"net/http"
)

func DecodeJSONBody(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		WriteFail(w, http.StatusBadRequest, "validation_error", "invalid request body", nil)
		return err
	}

	return nil
}
