package employee

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeListStore struct {
	returnEmployees []EmployeeResponse
	returnErr       error
	called          bool
}

func (f *fakeListStore) List() ([]EmployeeResponse, error) {
	f.called = true
	return f.returnEmployees, f.returnErr
}

func TestListEmployeesHappyPath(t *testing.T) {
	store := &fakeListStore{returnEmployees: []EmployeeResponse{
		{ID: 1, FullName: "Reza Harli", JobTitle: "Engineer", Country: "Indonesia", Salary: 5000025},
		{ID: 2, FullName: "Jane Doe", JobTitle: "Manager", Country: "United States", Salary: 8000000},
	}}
	handler := NewListHandler(store)

	r := chi.NewRouter()
	r.Get("/v1/employees", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/v1/employees", nil)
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

	emps, ok := data["employees"].([]interface{})
	if !ok {
		t.Fatalf("expected employees array")
	}

	if len(emps) != 2 {
		t.Fatalf("expected 2 employees, got %d", len(emps))
	}

	first := emps[0].(map[string]interface{})
	if first["id"].(float64) != 1 {
		t.Fatalf("expected id 1, got %v", first["id"])
	}
	if first["salary"].(float64) != 50000.25 {
		t.Fatalf("expected salary 50000.25, got %v", first["salary"])
	}

	if !store.called {
		t.Fatalf("expected store called")
	}
}
