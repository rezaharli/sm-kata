package metrics

import (
	"testing"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
)

func TestCountryMetricsMultipleEmployees(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)
	if err := seedEmployee(dbConn, "India", "Engineer", 100000); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := seedEmployee(dbConn, "India", "Engineer", 200000); err != nil {
		t.Fatalf("seed: %v", err)
	}

	metrics, ok, err := repo.CountryMetrics("India")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected metrics to exist")
	}
	if metrics.MinSalary != int64(100000) {
		t.Fatalf("expected min 100000, got %d", metrics.MinSalary)
	}
	if metrics.MaxSalary != int64(200000) {
		t.Fatalf("expected max 200000, got %d", metrics.MaxSalary)
	}
	if metrics.AvgSalary != int64(150000) {
		t.Fatalf("expected avg 150000, got %d", metrics.AvgSalary)
	}
}

func TestCountryMetricsAvgPrecision(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)
	if err := seedEmployee(dbConn, "India", "Engineer", 100001); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := seedEmployee(dbConn, "India", "Engineer", 100002); err != nil {
		t.Fatalf("seed: %v", err)
	}

	metrics, ok, err := repo.CountryMetrics("India")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected metrics to exist")
	}
	if metrics.AvgSalary != int64(100001) {
		t.Fatalf("expected avg 100001, got %d", metrics.AvgSalary)
	}
}

func TestCountryMetricsSingleEmployee(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)
	if err := seedEmployee(dbConn, "India", "Engineer", 150000); err != nil {
		t.Fatalf("seed: %v", err)
	}

	metrics, ok, err := repo.CountryMetrics("India")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected metrics to exist")
	}
	if metrics.MinSalary != int64(150000) || metrics.MaxSalary != int64(150000) || metrics.AvgSalary != int64(150000) {
		t.Fatalf("expected min=max=avg=150000, got min=%d max=%d avg=%d", metrics.MinSalary, metrics.MaxSalary, metrics.AvgSalary)
	}
}

func TestCountryMetricsNoRows(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)

	_, ok, err := repo.CountryMetrics("India")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected no metrics")
	}
}

func TestJobTitleMetricsMultipleEmployees(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)
	if err := seedEmployee(dbConn, "India", "Engineer", 100000); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := seedEmployee(dbConn, "United States", "Engineer", 200000); err != nil {
		t.Fatalf("seed: %v", err)
	}

	metrics, ok, err := repo.JobTitleMetrics("Engineer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected metrics to exist")
	}
	if metrics.AvgSalary != int64(150000) {
		t.Fatalf("expected avg 150000, got %d", metrics.AvgSalary)
	}
}

func TestJobTitleMetricsNoRows(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)

	_, ok, err := repo.JobTitleMetrics("Engineer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected no metrics")
	}
}
