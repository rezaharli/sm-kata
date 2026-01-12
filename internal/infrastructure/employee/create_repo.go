package employee

import (
	"database/sql"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

type CreateRepo struct {
	DB     *sql.DB
	logger db.OpLogger
}

func (r *CreateRepo) Create(emp httpEmployee.CreateEmployee) (int, error) {
	res, err := r.DB.Exec(
		`INSERT INTO employees (full_name, job_title, country, salary) VALUES (?, ?, ?, ?)`,
		emp.FullName, emp.JobTitle, emp.Country, emp.Salary,
	)
	if err != nil {
		r.logger.Error("create", err)
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		r.logger.Error("create", err)
		return 0, err
	}
	return int(id), nil
}
