package salary

import (
	"database/sql"

	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/salary"
)

type EmployeeRepo struct {
	DB     *sql.DB
	logger db.OpLogger
}

func (r *EmployeeRepo) GetByID(id int) (salary.EmployeeInfo, bool, error) {
	row := r.DB.QueryRow(`SELECT id, country, salary FROM employees WHERE id = ?`, id)
	var emp salary.EmployeeInfo
	if err := row.Scan(&emp.ID, &emp.Country, &emp.Salary); err != nil {
		if err == sql.ErrNoRows {
			return salary.EmployeeInfo{}, false, nil
		}
		r.logger.Error("calc", err)
		return salary.EmployeeInfo{}, false, err
	}

	return emp, true, nil
}
