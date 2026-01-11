package employee

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi"
)

type fakeCreateStore struct {
	lastEmployee CreateEmployee
	called       bool
	returnID     int
}

func (f *fakeCreateStore) Create(employee CreateEmployee) (int, error) {
	f.called = true
	f.lastEmployee = employee
	return f.returnID, nil
}

func TestCreateEmployeeHappyPath(t *testing.T) {
	store := &fakeCreateStore{returnID: 1}
	handler := NewCreateHandler(store)

	payload := map[string]interface{}{
		"full_name": "Reza Harli",
		"job_title": "Engineer",
		"country":   "Indonesia",
		"salary":    50000.25,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/employees", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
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

	emp, ok := data["employee"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected employee object")
	}

	if emp["id"].(float64) != 1 {
		t.Fatalf("expected id 1, got %v", emp["id"])
	}
	if emp["full_name"] != "Reza Harli" {
		t.Fatalf("expected full_name Reza Harli, got %v", emp["full_name"])
	}
	if emp["job_title"] != "Engineer" {
		t.Fatalf("expected job_title Engineer, got %v", emp["job_title"])
	}
	if emp["country"] != "Indonesia" {
		t.Fatalf("expected country Indonesia, got %v", emp["country"])
	}
	if emp["salary"].(float64) != 50000.25 {
		t.Fatalf("expected salary 50000.25, got %v", emp["salary"])
	}

	if !store.called {
		t.Fatalf("expected store create called")
	}
	if store.lastEmployee.Salary != 5000025 {
		t.Fatalf("expected salary 5000025, got %d", store.lastEmployee.Salary)
	}

	if store.lastEmployee.FullName != "Reza Harli" {
		t.Fatalf("expected stored full_name Reza Harli, got %q", store.lastEmployee.FullName)
	}
	if store.lastEmployee.JobTitle != "Engineer" {
		t.Fatalf("expected stored job_title Engineer, got %q", store.lastEmployee.JobTitle)
	}
	if store.lastEmployee.Country != "Indonesia" {
		t.Fatalf("expected stored country Indonesia, got %q", store.lastEmployee.Country)
	}
}

func TestCreateEmployeeValidationErrors(t *testing.T) {
	store := &fakeCreateStore{returnID: 1}
	handler := NewCreateHandler(store)

	cases := []struct {
		name    string
		body    map[string]interface{}
		field   string
		message string
	}{
		{
			name:  "missing salary",
			body:  map[string]interface{}{"full_name": "Reza", "job_title": "Engineer", "country": "Indonesia"},
			field: "salary",
		},
		{
			name:    "negative salary",
			body:    map[string]interface{}{"full_name": "Reza", "job_title": "Engineer", "country": "Indonesia", "salary": -1.0},
			field:   "salary",
			message: "must be greater than 0",
		},
		{
			name:  "missing full_name",
			body:  map[string]interface{}{"job_title": "Engineer", "country": "Indonesia", "salary": 500.0},
			field: "full_name",
		},
		{
			name:  "missing job_title",
			body:  map[string]interface{}{"full_name": "Reza", "country": "Indonesia", "salary": 500.0},
			field: "job_title",
		},
		{
			name:  "missing country",
			body:  map[string]interface{}{"full_name": "Reza", "job_title": "Engineer", "salary": 500.0},
			field: "country",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			req := httptest.NewRequest(http.MethodPost, "/v1/employees", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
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

			fields, ok := data["fields"].(map[string]interface{})
			if !ok {
				t.Fatalf("expected fields object")
			}

			if _, ok := fields[tt.field]; !ok {
				t.Fatalf("expected field error for %s", tt.field)
			}
		})
	}

	if store.called {
		t.Fatalf("expected store not called on validation errors")
	}
}

func TestCreateEmployeeValidationWrongTypes(t *testing.T) {
	store := &fakeCreateStore{returnID: 1}
	handler := NewCreateHandler(store)

	payload := map[string]interface{}{
		"full_name": "Reza",
		"job_title": "Engineer",
		"country":   "Indonesia",
		"salary":    "invalid",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/employees", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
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

	if data["code"] != "validation_error" {
		t.Fatalf("expected code validation_error, got %v", data["code"])
	}
	if data["message"] != "invalid request body" {
		t.Fatalf("expected message invalid request body, got %v", data["message"])
	}

	if store.called {
		t.Fatalf("expected store not called on invalid types")
	}
}

var _ = httpapi.Success
