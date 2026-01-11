package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type samplePayload struct {
	Name string `json:"name"`
}

func TestDecodeJSONBodyMalformedJSON(t *testing.T) {
	requestBody := []byte(`{"name": "broken"`)
	req := httptest.NewRequest(http.MethodPost, "/employees", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	var payload samplePayload
	if err := DecodeJSONBody(rec, req, &payload); err == nil {
		t.Fatalf("expected error for malformed json")
	}

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	data, ok := got["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data object in response")
	}

	if data["code"] != "validation_error" {
		t.Fatalf("expected code validation_error, got %v", data["code"])
	}
	if data["message"] != "invalid request body" {
		t.Fatalf("expected message invalid request body, got %v", data["message"])
	}
}
