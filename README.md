# Incubyte Salary Management Kata

## Table of Contents

- [Overview](#overview)
- [Tech Stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Setup](#setup)
- [Run](#run)
- [API Endpoints](#api-endpoints)
- [Tests](#tests)

## Overview

This project implements the Incubyte Salary Management kata using Go, chi, and SQLite. It provides employee CRUD, salary calculation, and salary metrics endpoints with consistent JSend responses and a focus on clean architecture and TDD.

## Tech Stack

- Go 1.21
- chi (HTTP router)
- SQLite (via modernc.org/sqlite)

## Prerequisites

- Go 1.21+

## Setup

1. Copy the example environment file and adjust as needed:

```bash
cp .env.example .env
```

2. Install dependencies:

```bash
go mod tidy
```

## Run

Start the server:

```bash
go run ./cmd/server
```

The server listens on `APP_PORT` (default 8080).

### Docker Compose

Build and run with Compose:

```bash
docker compose up --build
```

Stop the stack:

```bash
docker compose down
```

## API Endpoints

Base URL: `http://localhost:8080`

### Employees

- `POST /v1/employees`
- `GET /v1/employees/{id}`
- `GET /v1/employees`
- `PUT /v1/employees/{id}`
- `DELETE /v1/employees/{id}`

### Salary

- `POST /v1/employees/{id}/salary/calculate`

### Salary Metrics

- `GET /metrics/salary/country/{country}`
- `GET /metrics/salary/job-title/{jobTitle}`

### Health

- `GET /healthz`

## API Documentation

All responses use JSend envelopes.

### Create Employee

Request:

```json
{
  "full_name": "Reza Harli",
  "job_title": "Engineer",
  "country": "Indonesia",
  "salary": 50000.25
}
```

Response (201):

```json
{
  "status": "success",
  "data": {
    "employee": {
      "id": 1,
      "full_name": "Reza Harli",
      "job_title": "Engineer",
      "country": "Indonesia",
      "salary": 50000.25
    }
  }
}
```

### Get Employee


### List Employees

Response (200):

```json
{
  "status": "success",
  "data": {
    "employees": [
      {
        "id": 1,
        "full_name": "Reza Harli",
        "job_title": "Engineer",
        "country": "Indonesia",
        "salary": 50000.25
      }
    ]
  }
}
```

### Update Employee

Request:

```json
{
  "full_name": "Reza Harli Updated",
  "job_title": "Senior Engineer",
  "country": "Indonesia",
  "salary": 60000.10
}
```

Response (200):

```json
{
  "status": "success",
  "data": {
    "employee": {
      "id": 1,
      "full_name": "Reza Harli Updated",
      "job_title": "Senior Engineer",
      "country": "Indonesia",
      "salary": 60000.1
    }
  }
}
```

### Delete Employee

Response (200):

```json
{
  "status": "success",
  "data": null
}
```

### Salary Calculation

Response (200):

```json
{
  "status": "success",
  "data": {
    "employee_id": 1,
    "country": "India",
    "gross_salary": 50000.25,
    "deductions": {
      "tds_rate": 10,
      "tds_amount": 5000.02
    },
    "net_salary": 45000.23
  }
}
```

### Salary Metrics (Country)

Response (200):

```json
{
  "status": "success",
  "data": {
    "country": "India",
    "min_salary": 1000.0,
    "max_salary": 2000.0,
    "avg_salary": 1500.0
  }
}
```

### Salary Metrics (Job Title)

Response (200):

```json
{
  "status": "success",
  "data": {
    "job_title": "Engineer",
    "avg_salary": 1500.0
  }
}
```

### Health Check

Response (200):

```json
{
  "status": "success",
  "data": {
    "status": "ok"
  }
}
```

### Error Envelopes

Validation failure (400):

```json
{
  "status": "fail",
  "data": {
    "code": "validation_error",
    "message": "validation failed",
    "fields": {
      "salary": ["must be greater than 0"]
    }
  }
}
```

Not found (404):

```json
{
  "status": "fail",
  "data": {
    "code": "not_found",
    "message": "employee not found"
  }
}
```

Internal error (500):

```json
{
  "status": "error",
  "message": "an internal server error occurred",
  "code": "internal_error"
}
```

## Tests

Run the full test suite:

```bash
go test ./...
```

## Implementation Notes

This project was developed with AI assistance to speed up routine tasks while keeping decisions and validations explicit.

### Where AI Was Used

- TDD scaffolding: generating initial RED tests and stubs for handlers, repositories, and domain logic.
- Refactors: extracting helpers and reducing duplication (e.g., shared parsing/response helpers).
- Documentation: drafting README structure and command snippets.
- AI Tools: OpenSpec workflow (`https://github.com/Fission-AI/OpenSpec`).

### How AI Was Used

- Prompts focused on specific tasks, for example:
  - “Create RED tests for GET /metrics/salary/country/{country}.”
  - “Refactor metrics aggregation into a shared helper.”
  - “Wire SQLite repo into handlers and update router.”
- Outputs were always validated by running targeted tests (`go test ./...`) and checking specs.

### Rationale

- AI was used to accelerate repetitive code edits and to enforce consistency across layers.
- Final decisions, architecture direction, and validation steps were confirmed by running tests and manually reviewing diffs.
