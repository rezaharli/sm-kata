package employee

import (
	"database/sql"

	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

type CreateRepo struct {
	DB *sql.DB
}

func (r *CreateRepo) Create(emp httpEmployee.CreateEmployee) (int, error) {
	res, err := r.DB.Exec(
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
