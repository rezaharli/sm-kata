package httpapi

import (
	"encoding/json"
	"net/http"
)

func WriteSuccess(w http.ResponseWriter, status int, data interface{}) error {
	return writeJSON(w, status, Success(data))
}

func WriteFail(w http.ResponseWriter, status int, code, message string, fields map[string][]string) error {
	return writeJSON(w, status, Fail(code, message, fields))
}

func WriteError(w http.ResponseWriter, status int, code, message string) error {
	return writeJSON(w, status, Error(code, message))
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(payload)
}
