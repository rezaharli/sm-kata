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

type fakeJobTitleRepo struct {
	returnMetrics domainMetrics.JobTitleMetrics
	exists        bool
	returnErr     error
}

func (f *fakeJobTitleRepo) JobTitleMetrics(_ string) (domainMetrics.JobTitleMetrics, bool, error) {
	return f.returnMetrics, f.exists, f.returnErr
}

func TestJobTitleMetricsRouteMissing(t *testing.T) {
	mux := router.New(nil, nil, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/job-title/Engineer", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestJobTitleMetricsValidationEmptyJobTitle(t *testing.T) {
	handler := NewJobTitleHandler(&fakeJobTitleRepo{})

	r := chi.NewRouter()
	r.Get("/metrics/salary/job-title/{jobTitle}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/job-title/%20", nil)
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

	if _, ok := fields["job_title"]; !ok {
		t.Fatalf("expected job_title field error")
	}
}

func TestJobTitleMetricsEmptyResult(t *testing.T) {
	store := &fakeJobTitleRepo{exists: false}
	handler := NewJobTitleHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/job-title/{jobTitle}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/job-title/Engineer", nil)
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

func TestJobTitleMetricsSuccess(t *testing.T) {
	store := &fakeJobTitleRepo{exists: true, returnMetrics: domainMetrics.JobTitleMetrics{JobTitle: "Engineer", AvgSalary: 150000}}
	handler := NewJobTitleHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/job-title/{jobTitle}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/job-title/Engineer", nil)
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

	if data["job_title"] != "Engineer" {
		t.Fatalf("expected job_title Engineer, got %v", data["job_title"])
	}
	if data["avg_salary"].(float64) != 1500.00 {
		t.Fatalf("expected avg_salary 1500.00, got %v", data["avg_salary"])
	}
}

func TestJobTitleMetricsRepoError(t *testing.T) {
	store := &fakeJobTitleRepo{returnErr: errors.New("db error")}
	handler := NewJobTitleHandler(store)

	r := chi.NewRouter()
	r.Get("/metrics/salary/job-title/{jobTitle}", handler.ServeHTTP)

	req := httptest.NewRequest(http.MethodGet, "/metrics/salary/job-title/Engineer", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
