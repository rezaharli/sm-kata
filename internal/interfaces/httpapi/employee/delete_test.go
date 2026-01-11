package employee

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeDeleteStore struct {
	called    bool
	lastID    int
	exists    bool
	returnErr error
}

func (f *fakeDeleteStore) Delete(id int) (bool, error) {
	f.called = true
	f.lastID = id
	return f.exists, f.returnErr
}

func TestDeleteEmployeeHappyPath(t *testing.T) {
	store := &fakeDeleteStore{exists: true}
	handler := NewDeleteHandler(store)

	r := chi.NewRouter()
	r.Delete("/v1/employees/{id}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodDelete, "/v1/employees/1", nil)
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
}

func TestDeleteEmployeeNotFound(t *testing.T) {
	store := &fakeDeleteStore{exists: false}
	handler := NewDeleteHandler(store)

	r := chi.NewRouter()
	r.Delete("/v1/employees/{id}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodDelete, "/v1/employees/999", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
