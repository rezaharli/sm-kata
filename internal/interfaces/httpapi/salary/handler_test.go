package salary

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeCalcStore struct{}

func (fakeCalcStore) GetByID(_ int) (EmployeeInfo, bool, error) {
	return EmployeeInfo{}, false, nil
}

func TestSalaryCalculateInvalidID(t *testing.T) {
	handler := NewCalculateHandler(fakeCalcStore{})

	r := chi.NewRouter()
	r.Post("/employees/{id}/salary/calculate", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodPost, "/employees/abc/salary/calculate", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
