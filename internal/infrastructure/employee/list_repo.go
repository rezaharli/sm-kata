package employee

import (
	"database/sql"

	httpEmployee "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
)

type ListRepo struct {
	DB *sql.DB
}

func (r *ListRepo) List() ([]httpEmployee.EmployeeResponse, error) {
	rows, err := r.DB.Query(`SELECT id, full_name, job_title, country, salary FROM employees ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []httpEmployee.EmployeeResponse
	for rows.Next() {
		var emp httpEmployee.EmployeeResponse
		if err := rows.Scan(&emp.ID, &emp.FullName, &emp.JobTitle, &emp.Country, &emp.Salary); err != nil {
			return nil, err
		}
		employees = append(employees, emp)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return employees, nil
}
