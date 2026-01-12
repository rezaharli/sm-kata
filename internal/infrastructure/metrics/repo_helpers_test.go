package metrics

import "database/sql"

func seedEmployee(db *sql.DB, country, jobTitle string, salary int) error {
	_, err := db.Exec(
		`INSERT INTO employees (full_name, job_title, country, salary) VALUES (?, ?, ?, ?)`,
		"Test User", jobTitle, country, salary,
	)
	return err
}
