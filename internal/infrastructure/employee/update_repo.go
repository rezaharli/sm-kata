package employee

import (
	"database/sql"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

type UpdateRepo struct {
	DB     *sql.DB
	logger db.OpLogger
}

func (r *UpdateRepo) Update(id int, emp httpEmployee.EmployeeResponse) (bool, error) {
	res, err := r.DB.Exec(
		`UPDATE employees SET full_name = ?, job_title = ?, country = ?, salary = ? WHERE id = ?`,
		emp.FullName, emp.JobTitle, emp.Country, emp.Salary, id,
	)
	if err != nil {
		r.logger.Error("update", err)
		return false, err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		r.logger.Error("update", err)
		return false, err
	}
	return rows > 0, nil
}
