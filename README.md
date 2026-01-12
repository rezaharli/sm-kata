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
