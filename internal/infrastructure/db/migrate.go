package db

import "database/sql"

// Migrate applies schema changes for the database.
func Migrate(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS employees (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			full_name TEXT NOT NULL,
			job_title TEXT NOT NULL,
			country TEXT NOT NULL,
			salary INTEGER NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now'))
		)
	`

	_, err := db.Exec(query)
	return err
}
