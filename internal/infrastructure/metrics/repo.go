package metrics

import (
	"database/sql"
	"fmt"

	httpMetrics "incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/metrics"
)

type Repo struct {
	DB *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

type aggregation struct {
	count int
	min   sql.NullInt64
	max   sql.NullInt64
	sum   sql.NullInt64
}

func (r *Repo) CountryMetrics(country string) (httpMetrics.CountryMetrics, bool, error) {
	agg, ok, err := r.countryAggregation(country)
	if err != nil {
		return httpMetrics.CountryMetrics{}, false, err
	}
	if !ok {
		return httpMetrics.CountryMetrics{}, false, nil
	}

	avg := agg.sum.Int64 / int64(agg.count)
	return httpMetrics.CountryMetrics{
		Country:   country,
		MinSalary: agg.min.Int64,
		MaxSalary: agg.max.Int64,
		AvgSalary: avg,
	}, true, nil
}

func (r *Repo) JobTitleMetrics(jobTitle string) (httpMetrics.JobTitleMetrics, bool, error) {
	agg, ok, err := r.jobTitleAggregation(jobTitle)
	if err != nil {
		return httpMetrics.JobTitleMetrics{}, false, err
	}
	if !ok {
		return httpMetrics.JobTitleMetrics{}, false, nil
	}

	avg := agg.sum.Int64 / int64(agg.count)
	return httpMetrics.JobTitleMetrics{
		JobTitle:  jobTitle,
		AvgSalary: avg,
	}, true, nil
}

func (r *Repo) countryAggregation(country string) (aggregation, bool, error) {
	row := r.DB.QueryRow(
		`SELECT COUNT(1), MIN(salary), MAX(salary), SUM(salary) FROM employees WHERE country = ?`,
		country,
	)

	var agg aggregation
	if err := row.Scan(&agg.count, &agg.min, &agg.max, &agg.sum); err != nil {
		return aggregation{}, false, fmt.Errorf("country metrics query: %w", err)
	}
	if agg.count == 0 || !agg.min.Valid || !agg.max.Valid || !agg.sum.Valid {
		return aggregation{}, false, nil
	}

	return agg, true, nil
}

func (r *Repo) jobTitleAggregation(jobTitle string) (aggregation, bool, error) {
	row := r.DB.QueryRow(
		`SELECT COUNT(1), MIN(salary), MAX(salary), SUM(salary) FROM employees WHERE job_title = ?`,
		jobTitle,
	)

	var agg aggregation
	if err := row.Scan(&agg.count, &agg.min, &agg.max, &agg.sum); err != nil {
		return aggregation{}, false, fmt.Errorf("job title metrics query: %w", err)
	}
	if agg.count == 0 || !agg.min.Valid || !agg.max.Valid || !agg.sum.Valid {
		return aggregation{}, false, nil
	}

	return agg, true, nil
}
