package employee

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeGetStore struct {
	returnEmployee EmployeeResponse
	exists         bool
	returnErr      error
	calledID       int
}

func (f *fakeGetStore) GetByID(id int) (EmployeeResponse, bool, error) {
	f.calledID = id
	return f.returnEmployee, f.exists, f.returnErr
}

func TestGetEmployeeHappyPath(t *testing.T) {
	store := &fakeGetStore{returnEmployee: EmployeeResponse{
		ID:       1,
		FullName: "Reza Harli",
		JobTitle: "Engineer",
		Country:  "Indonesia",
		Salary:   5000025,
	}, exists: true}
	handler := NewGetHandler(store)

	r := chi.NewRouter()
	r.Get("/v1/employees/{id}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/v1/employees/1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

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

	payload, ok := data["employee"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected employee object")
	}

	if payload["id"].(float64) != 1 {
		t.Fatalf("expected id 1, got %v", payload["id"])
	}
	if payload["full_name"] != "Reza Harli" {
		t.Fatalf("expected full_name Reza Harli, got %v", payload["full_name"])
	}
	if payload["job_title"] != "Engineer" {
		t.Fatalf("expected job_title Engineer, got %v", payload["job_title"])
	}
	if payload["country"] != "Indonesia" {
		t.Fatalf("expected country Indonesia, got %v", payload["country"])
	}
	if payload["salary"].(float64) != 50000.25 {
		t.Fatalf("expected salary 50000.25, got %v", payload["salary"])
	}
}

func TestGetEmployeeNotFound(t *testing.T) {
	store := &fakeGetStore{exists: false}
	handler := NewGetHandler(store)

	r := chi.NewRouter()
	r.Get("/v1/employees/{id}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/v1/employees/999", nil)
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

func TestGetEmployeeInvalidID(t *testing.T) {
	store := &fakeGetStore{}
	handler := NewGetHandler(store)

	r := chi.NewRouter()
	r.Get("/v1/employees/{id}", handler.ServeHTTP)

	cases := []string{"abc", "0", "-1"}
	for _, id := range cases {
		req := httptest.NewRequest(http.MethodGet, "/v1/employees/"+id, nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
	}

	if store.calledID != 0 {
		t.Fatalf("expected store not called for invalid IDs")
	}
}
