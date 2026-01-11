package db

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestMigrateCreatesEmployeesTable(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	row := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name='employees'`)
	var name string
	if err := row.Scan(&name); err != nil {
		t.Fatalf("expected employees table to exist, scan error: %v", err)
	}
	if name != "employees" {
		t.Fatalf("expected table name employees, got %q", name)
	}
}
