package db

import "database/sql"

// Migrate applies schema changes for the database.
func Migrate(_ *sql.DB) error {
	return nil
}
