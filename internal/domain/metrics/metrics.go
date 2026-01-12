package metrics

type CountryMetrics struct {
	Country   string
	MinSalary int64
	MaxSalary int64
	AvgSalary int64
}

type JobTitleMetrics struct {
	JobTitle  string
	AvgSalary int64
}
