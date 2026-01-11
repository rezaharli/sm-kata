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
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/employee"
	"incubyte-sm-kata-rezaharli/internal/interfaces/httpapi/router"
)

type createRepo struct {
	db *sql.DB
}

func (r *createRepo) Create(emp employee.CreateEmployee) (int, error) {
	res, err := r.db.Exec(
		`INSERT INTO employees (full_name, job_title, country, salary) VALUES (?, ?, ?, ?)`,
		emp.FullName, emp.JobTitle, emp.Country, emp.Salary,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func main() {
	if err := config.LoadEnv(".env"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("load env: %v", err)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("APP_DB_PATH")
	if dbPath == "" {
		dbPath = "app.db"
	}

	dbConn, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", dbPath))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer dbConn.Close()

	if err := db.Migrate(dbConn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	createHandler := employee.NewCreateHandler(&createRepo{db: dbConn})
	routes := []string{
		"POST /v1/employees",
	}
	mux := router.New(createHandler)

	for _, route := range routes {
		log.Println(route)
	}
	log.Printf("listening on :%s", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}
