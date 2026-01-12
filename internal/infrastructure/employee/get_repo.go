package employee

import (
	"database/sql"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

type GetRepo struct {
	DB     *sql.DB
	logger db.OpLogger
}

func (r *GetRepo) GetByID(id int) (httpEmployee.EmployeeResponse, bool, error) {
	row := r.DB.QueryRow(
		`SELECT id, full_name, job_title, country, salary FROM employees WHERE id = ?`,
		id,
	)

	var emp httpEmployee.EmployeeResponse
	if err := row.Scan(&emp.ID, &emp.FullName, &emp.JobTitle, &emp.Country, &emp.Salary); err != nil {
		if err == sql.ErrNoRows {
			return httpEmployee.EmployeeResponse{}, false, nil
		}
		r.logger.Error("get", err)
		return httpEmployee.EmployeeResponse{}, false, err
	}

	return emp, true, nil
}
