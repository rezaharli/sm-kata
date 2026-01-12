package employee

import (
	"bytes"
	"database/sql"
	"log"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

func TestCreateRepoLogsErrors(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(nil)
		log.SetFlags(log.LstdFlags)
	})

	dbConn, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := dbConn.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	repo := &CreateRepo{DB: dbConn}
	_, err = repo.Create(httpEmployee.CreateEmployee{FullName: "A", JobTitle: "B", Country: "C", Salary: 100})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !strings.Contains(out.String(), "create") {
		t.Fatalf("expected log to mention create, got %q", out.String())
	}
}
