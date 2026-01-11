package metrics

import "database/sql"

type Repo struct {
	DB *sql.DB
}

type CountryMetrics struct {
	Country   string
	MinSalary int
	MaxSalary int
	AvgSalary int
}

type JobTitleMetrics struct {
	JobTitle  string
	AvgSalary int
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

func (r *Repo) CountryMetrics(country string) (CountryMetrics, bool, error) {
	row := r.DB.QueryRow(
		`SELECT COUNT(1), MIN(salary), MAX(salary), SUM(salary) FROM employees WHERE country = ?`,
		country,
	)

	var count int
	var min sql.NullInt64
	var max sql.NullInt64
	var sum sql.NullInt64
	if err := row.Scan(&count, &min, &max, &sum); err != nil {
		return CountryMetrics{}, false, err
	}
	if count == 0 || !min.Valid || !max.Valid || !sum.Valid {
		return CountryMetrics{}, false, nil
	}

	avg := int(sum.Int64 / int64(count))
	return CountryMetrics{
		Country:   country,
		MinSalary: int(min.Int64),
		MaxSalary: int(max.Int64),
		AvgSalary: avg,
	}, true, nil
}

func (r *Repo) JobTitleMetrics(jobTitle string) (JobTitleMetrics, bool, error) {
	row := r.DB.QueryRow(
		`SELECT COUNT(1), SUM(salary) FROM employees WHERE job_title = ?`,
		jobTitle,
	)

	var count int
	var sum sql.NullInt64
	if err := row.Scan(&count, &sum); err != nil {
		return JobTitleMetrics{}, false, err
	}
	if count == 0 || !sum.Valid {
		return JobTitleMetrics{}, false, nil
	}

	avg := int(sum.Int64 / int64(count))
	return JobTitleMetrics{
		JobTitle:  jobTitle,
		AvgSalary: avg,
	}, true, nil
}
