package employee

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeUpdateStore struct {
	lastID       int
	lastEmployee EmployeeResponse
	called       bool
	returnErr    error
}

func (f *fakeUpdateStore) Update(id int, emp EmployeeResponse) (bool, error) {
	f.called = true
	f.lastID = id
	f.lastEmployee = emp
	return f.returnErr == nil, f.returnErr
}

func TestUpdateEmployeeHappyPath(t *testing.T) {
	store := &fakeUpdateStore{}
	handler := NewUpdateHandler(store)

	r := chi.NewRouter()
	r.Put("/v1/employees/{id}", handler.ServeHTTP)

	payload := map[string]interface{}{
		"full_name": "Reza Harli Updated",
		"job_title": "Senior Engineer",
		"country":   "Indonesia",
		"salary":    60000.10,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/v1/employees/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if !store.called {
		t.Fatalf("expected store called")
	}
	if store.lastID != 1 {
		t.Fatalf("expected id 1, got %d", store.lastID)
	}
	if store.lastEmployee.Salary != 6000010 {
		t.Fatalf("expected salary 6000010, got %d", store.lastEmployee.Salary)
	}
}

func TestUpdateEmployeeMissingFields(t *testing.T) {
	store := &fakeUpdateStore{}
	handler := NewUpdateHandler(store)

	r := chi.NewRouter()
	r.Put("/v1/employees/{id}", handler.ServeHTTP)

	payload := map[string]interface{}{
		"full_name": "Reza Harli Updated",
		"country":   "Indonesia",
		"salary":    60000.10,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/v1/employees/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if store.called {
		t.Fatalf("expected store not called")
	}
}

func TestUpdateEmployeeNotFound(t *testing.T) {
	store := &fakeUpdateStore{returnErr: ErrEmployeeNotFound{ID: 999}}
	handler := NewUpdateHandler(store)

	r := chi.NewRouter()
	r.Put("/v1/employees/{id}", handler.ServeHTTP)

	payload := map[string]interface{}{
		"full_name": "Reza Harli Updated",
		"job_title": "Senior Engineer",
		"country":   "Indonesia",
		"salary":    60000.10,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/v1/employees/999", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
