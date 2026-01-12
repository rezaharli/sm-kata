package metrics

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	domainMetrics "incubyte-sm-kata-rezaharli/internal/domain/metrics"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/router"
)

var errFake = errors.New("db error")

type fakeCountryRepo struct {
	returnMetrics domainMetrics.CountryMetrics
	exists        bool
	returnErr     error
}

func (f *fakeCountryRepo) CountryMetrics(_ string) (domainMetrics.CountryMetrics, bool, error) {
	return f.returnMetrics, f.exists, f.returnErr
}

func TestCountryMetricsRouteMissing(t *testing.T) {
	mux := router.New(nil, nil, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/country/India", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCountryMetricsValidationEmptyCountry(t *testing.T) {
	handler := NewCountryHandler(&fakeCountryRepo{})

	r := chi.NewRouter()
	r.Get("/metrics/salary/country/{country}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/country/%20", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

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

	if _, ok := fields["country"]; !ok {
		t.Fatalf("expected country field error")
	}
}

func TestCountryMetricsEmptyResult(t *testing.T) {
	store := &fakeCountryRepo{exists: false}
	handler := NewCountryHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/country/{country}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/country/India", nil)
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
}

func TestCountryMetricsRepoError(t *testing.T) {
	store := &fakeCountryRepo{returnErr: errFake}
	handler := NewCountryHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/country/{country}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/country/India", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["status"] != "error" {
		t.Fatalf("expected status error, got %v", got["status"])
	}
}

func TestCountryMetricsSuccess(t *testing.T) {
	store := &fakeCountryRepo{exists: true, returnMetrics: domainMetrics.CountryMetrics{Country: "India", MinSalary: 100000, MaxSalary: 200000, AvgSalary: 150000}}
	handler := NewCountryHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/country/{country}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/country/India", nil)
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

	if data["country"] != "India" {
		t.Fatalf("expected country India, got %v", data["country"])
	}
	if data["min_salary"].(float64) != 1000.00 {
		t.Fatalf("expected min_salary 1000.00, got %v", data["min_salary"])
	}
	if data["max_salary"].(float64) != 2000.00 {
		t.Fatalf("expected max_salary 2000.00, got %v", data["max_salary"])
	}
	if data["avg_salary"].(float64) != 1500.00 {
		t.Fatalf("expected avg_salary 1500.00, got %v", data["avg_salary"])
	}
}
