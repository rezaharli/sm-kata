package health

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct {
	returnErr error
}

func (f fakePinger) Ping() error {
	return f.returnErr
}

func TestHealthHandlerSuccess(t *testing.T) {
	handler := NewHandler(nil)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["status"] != "success" {
		t.Fatalf("expected status success, got %v", got["status"])
	}

	data, ok := got["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data object")
	}

	if data["status"] != "ok" {
		t.Fatalf("expected data.status ok, got %v", data["status"])
	}
}

func TestHealthHandlerDBPingFailure(t *testing.T) {
	handler := NewHandler(fakePinger{returnErr: errors.New("db down")})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["status"] != "fail" {
		t.Fatalf("expected status fail, got %v", got["status"])
	}
}
