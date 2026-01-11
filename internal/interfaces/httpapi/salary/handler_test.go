package salary

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeCalcStore struct {
	returnInfo EmployeeInfo
	exists     bool
	returnErr  error
	lastID     int
}

func (f *fakeCalcStore) GetByID(id int) (EmployeeInfo, bool, error) {
	f.lastID = id
	return f.returnInfo, f.exists, f.returnErr
}

func TestSalaryCalculateInvalidID(t *testing.T) {
	handler := NewCalculateHandler(&fakeCalcStore{})

	r := chi.NewRouter()
	r.Post("/employees/{id}/salary/calculate", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodPost, "/employees/abc/salary/calculate", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestSalaryCalculateEmployeeNotFound(t *testing.T) {
	store := &fakeCalcStore{exists: false}
	handler := NewCalculateHandler(store)

	r := chi.NewRouter()
	r.Post("/employees/{id}/salary/calculate", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodPost, "/employees/999/salary/calculate", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["status"] != "fail" {
		t.Fatalf("expected status fail, got %v", got["status"])
	}

	data, ok := got["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data object")
	}
	if data["code"] != "not_found" {
		t.Fatalf("expected code not_found, got %v", data["code"])
	}
	if data["message"] != "employee not found" {
		t.Fatalf("expected message employee not found, got %v", data["message"])
	}
}

func TestSalaryCalculateWithEmployeeData(t *testing.T) {
	store := &fakeCalcStore{exists: true, returnInfo: EmployeeInfo{ID: 1, Country: "India", Salary: 100000}}
	handler := NewCalculateHandler(store)

	r := chi.NewRouter()
	r.Post("/employees/{id}/salary/calculate", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodPost, "/employees/1/salary/calculate", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
