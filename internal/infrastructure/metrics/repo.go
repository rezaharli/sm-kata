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

func (r *Repo) CountryMetrics(_ string) (CountryMetrics, bool, error) {
	return CountryMetrics{}, false, nil
}

func (r *Repo) JobTitleMetrics(_ string) (JobTitleMetrics, bool, error) {
	return JobTitleMetrics{}, false, nil
}
