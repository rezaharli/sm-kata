package metrics

import (
	"bytes"
	"database/sql"
	"log"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRepoLogsMetricsErrors(t *testing.T) {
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

	repo := &Repo{DB: dbConn}
	_, _, err = repo.CountryMetrics("India")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !strings.Contains(out.String(), "metrics") {
		t.Fatalf("expected log to mention metrics, got %q", out.String())
	}
}
