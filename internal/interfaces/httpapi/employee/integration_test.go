package employee

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/router"
)

type createRepo struct {
	db *sql.DB
}

func (r *createRepo) Create(emp CreateEmployee) (int, error) {
	res, err := r.db.Exec(
		`INSERT INTO employees (full_name, job_title, country, salary) VALUES (?, ?, ?, ?)`,
		emp.FullName, emp.JobTitle, emp.Country, emp.Salary,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func TestCreateEmployeePersistsToDB(t *testing.T) {
	dbConn := db.NewTestDB(t)
	defer dbConn.Close()

	mux := router.New(NewCreateHandler(&createRepo{db: dbConn}), nil, nil, nil, nil, nil, nil, nil, nil)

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

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	row := dbConn.QueryRow(`SELECT full_name, job_title, country, salary FROM employees WHERE id = 1`)
	var fullName string
	var jobTitle string
	var country string
	var salary int
	if err := row.Scan(&fullName, &jobTitle, &country, &salary); err != nil {
		t.Fatalf("scan: %v", err)
	}

	if fullName != "Reza Harli" {
		t.Fatalf("expected full_name Reza Harli, got %q", fullName)
	}
	if jobTitle != "Engineer" {
		t.Fatalf("expected job_title Engineer, got %q", jobTitle)
	}
	if country != "Indonesia" {
		t.Fatalf("expected country Indonesia, got %q", country)
	}
	if salary != 5000025 {
		t.Fatalf("expected salary 5000025, got %d", salary)
	}
}
