package metrics

import (
	"database/sql"
	"fmt"

	domainMetrics "incubyte-sm-kata-rezaharli/internal/domain/metrics"
	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
)

type Repo struct {
	DB     *sql.DB
	logger db.OpLogger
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

func (r *Repo) CountryMetrics(country string) (domainMetrics.CountryMetrics, bool, error) {
	agg, ok, err := r.countryAggregation(country)
	if err != nil {
		return domainMetrics.CountryMetrics{}, false, err
	}
	if !ok {
		return domainMetrics.CountryMetrics{}, false, nil
	}

	avg := agg.sum.Int64 / int64(agg.count)
	return domainMetrics.CountryMetrics{
		Country:   country,
		MinSalary: agg.min.Int64,
		MaxSalary: agg.max.Int64,
		AvgSalary: avg,
	}, true, nil
}

func (r *Repo) JobTitleMetrics(jobTitle string) (domainMetrics.JobTitleMetrics, bool, error) {
	agg, ok, err := r.jobTitleAggregation(jobTitle)
	if err != nil {
		return domainMetrics.JobTitleMetrics{}, false, err
	}
	if !ok {
		return domainMetrics.JobTitleMetrics{}, false, nil
	}

	avg := agg.sum.Int64 / int64(agg.count)
	return domainMetrics.JobTitleMetrics{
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
		r.logger.Error("metrics", err)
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
		r.logger.Error("metrics", err)
		return aggregation{}, false, fmt.Errorf("job title metrics query: %w", err)
	}
	if agg.count == 0 || !agg.min.Valid || !agg.max.Valid || !agg.sum.Valid {
		return aggregation{}, false, nil
	}

	return agg, true, nil
}
