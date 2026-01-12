package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite"

	"incubyte-sm-kata-rezaharli/internal/config"
	"incubyte-sm-kata-rezaharli/internal/infrastructure/db"
	infraEmployee "incubyte-sm-kata-rezaharli/internal/infrastructure/employee"
	infraMetrics "incubyte-sm-kata-rezaharli/internal/infrastructure/metrics"
	infraSalary "incubyte-sm-kata-rezaharli/internal/infrastructure/salary"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/health"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/metrics"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/router"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/salary"
)

func main() {
	if err := config.LoadEnv(".env"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("load env: %v", err)
	}
	if err := config.ValidateRequiredEnv([]string{"APP_PORT", "APP_DB_PATH"}); err != nil {
		log.Fatalf("config: %v", err)
	}

	port := os.Getenv("APP_PORT")
	dbPath := os.Getenv("APP_DB_PATH")

	dbConn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", dbPath))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer dbConn.Close()

	if err := db.Migrate(dbConn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	createHandler := employee.NewCreateHandler(&infraEmployee.CreateRepo{DB: dbConn})
	getHandler := employee.NewGetHandler(&infraEmployee.GetRepo{DB: dbConn})
	listHandler := employee.NewListHandler(&infraEmployee.ListRepo{DB: dbConn})
	updateHandler := employee.NewUpdateHandler(&infraEmployee.UpdateRepo{DB: dbConn})
	deleteHandler := employee.NewDeleteHandler(&infraEmployee.DeleteRepo{DB: dbConn})
	salaryHandler := salary.NewCalculateHandler(&infraSalary.EmployeeRepo{DB: dbConn})
	countryMetricsHandler := metrics.NewCountryHandler(&infraMetrics.Repo{DB: dbConn})
	jobTitleMetricsHandler := metrics.NewJobTitleHandler(&infraMetrics.Repo{DB: dbConn})
	routes := []string{
		"POST /v1/employees",
		"GET /v1/employees/{id}",
		"GET /v1/employees",
		"PUT /v1/employees/{id}",
		"DELETE /v1/employees/{id}",
		"POST /v1/employees/{id}/salary/calculate",
		"GET /metrics/salary/country/{country}",
		"GET /metrics/salary/job-title/{jobTitle}",
	}
	healthHandler := health.NewHandler(dbConn)
	mux := router.New(createHandler, getHandler, listHandler, updateHandler, deleteHandler, salaryHandler, countryMetricsHandler, jobTitleMetricsHandler, healthHandler)

	for _, route := range routes {
		log.Println(route)
	}
	log.Printf("listening on :%s", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}
