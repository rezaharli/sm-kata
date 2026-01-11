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
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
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
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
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
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
	}
}

func TestCountryMetricsNoRows(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)

	metrics, ok, err := repo.CountryMetrics("India")
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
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
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
	}
}

func TestJobTitleMetricsNoRows(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	repo := NewRepo(dbConn)

	metrics, ok, err := repo.JobTitleMetrics("Engineer")
	if err == nil {
		t.Fatalf("expected error, got metrics: %+v, ok=%v", metrics, ok)
	}
}
