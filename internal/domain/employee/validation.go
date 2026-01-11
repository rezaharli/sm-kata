package employee

import "strings"

type FieldErrors map[string][]string

func ValidateFields(fullName, jobTitle, country string, salary int) (Employee, FieldErrors) {
	fields := FieldErrors{}

	fullName = strings.TrimSpace(fullName)
	jobTitle = strings.TrimSpace(jobTitle)
	country = strings.TrimSpace(country)

	if fullName == "" {
		fields["full_name"] = []string{"is required"}
	}
	if jobTitle == "" {
		fields["job_title"] = []string{"is required"}
	}
	if country == "" {
		fields["country"] = []string{"is required"}
	}
	if salary <= 0 {
		fields["salary"] = []string{"must be greater than 0"}
	}

	emp := Employee{
		FullName: fullName,
		JobTitle: jobTitle,
		Country:  country,
		Salary:   salary,
	}

	if len(fields) > 0 {
		return Employee{}, fields
	}

	return emp, fields
}
