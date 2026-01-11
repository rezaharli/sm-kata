package employee

import (
	"errors"
	"strings"
)

var ErrInvalidEmployee = errors.New("invalid employee")

type Employee struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

func NewEmployee(fullName, jobTitle, country string, salary int) (Employee, error) {
	fullName = strings.TrimSpace(fullName)
	jobTitle = strings.TrimSpace(jobTitle)
	country = strings.TrimSpace(country)
	if fullName == "" || jobTitle == "" || country == "" || salary <= 0 {
		return Employee{}, ErrInvalidEmployee
	}

	return Employee{
		FullName: fullName,
		JobTitle: jobTitle,
		Country:  country,
		Salary:   salary,
	}, nil
}
