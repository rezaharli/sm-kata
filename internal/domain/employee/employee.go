package employee

import "errors"

var ErrInvalidEmployee = errors.New("invalid employee")

type Employee struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

func NewEmployee(fullName, jobTitle, country string, salary int) (Employee, error) {
	return Employee{}, nil
}
