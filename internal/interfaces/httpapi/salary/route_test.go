package salary

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/router"
)

type noopStore struct{}

func (noopStore) GetByID(_ int) (EmployeeInfo, bool, error) {
	return EmployeeInfo{}, false, nil
}

func TestSalaryCalculateRouteMissing(t *testing.T) {
	mux := router.New(nil, nil, nil, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/employees/1/salary/calculate", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	if rec.Body.Len() == 0 {
		t.Fatalf("expected body for missing route")
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["status"] != "fail" {
		t.Fatalf("expected status fail, got %v", got["status"])
	}
}
