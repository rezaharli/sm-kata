# Project Context

## Purpose

Implement the Incubyte Salary Management Kata as a small, production-style HTTP API.
The API provides:

- Employee CRUD persisted in SQLite
- Salary calculation by employee + gross salary
- Salary metrics (min/max/avg by country, avg by job title)

This repository is evaluated primarily on strict TDD, code quality, and clear incremental commits.

## Tech Stack

- Go (stdlib `net/http`, `testing`, `httptest`)
- Router: `github.com/go-chi/chi/v5`
- Database: SQLite
  - Preferred driver: `modernc.org/sqlite` (pure Go, CI-friendly)
- JSON: `encoding/json`
- Response convention: JSend (`status: success|fail|error`)

## Project Conventions

### Code Style

- Run `gofmt` on all Go files before committing.
- Prefer clear naming over abbreviations.
- Keep handlers thin; move logic into domain/services/repositories.
- JSON field names use `snake_case` (e.g., `full_name`, `job_title`).
- Configuration:
  - Load all configurable app variables (base URLs, ports, passwords, database config) from `.env`.
  - Commit `.env.example` with documented keys and sample values.
- Money values:
  - API accepts decimal salary values with up to 2 decimal places (major units).
  - Handlers convert to integer minor units (`salary_cents = salary * 100`) for storage and computation.
  - All persistence and calculations use integer minor units only.
  - API responses return decimal salary values (major units) derived from minor units.

### Architecture Patterns

- Domain-Driven Design (DDD):
  - `internal/domain` for aggregates, value objects, and domain services
  - `internal/application` for use cases (commands/queries orchestration)
  - `internal/infrastructure` for SQLite repositories and adapters
  - `internal/interfaces/httpapi` for routing/handlers and request/response types
- CQRS:
  - Commands: create/update/delete employee, salary calculation
  - Queries: read employee(s), salary metrics
  - Separate command/query handlers and repository interfaces
- Repository interfaces:
  - Command repositories for writes (Create, Update, Delete)
  - Query repositories for reads (GetByID, List, Metrics)
- Centralized helpers:
  - JSend response writer (`success`, `fail`, `error`)
  - Request decoding + common error mapping
  - Path param parsing (`id` must be positive int)
- Interface seams for testability:
  - Define interfaces at the consumer (handlers/use cases).
  - Dependency injection via constructors; avoid global singletons.
- Lightweight CQRS:
  - Command side: Create/Update/Delete and salary calculation request handling.
  - Query side: GetByID/List and salary metrics queries.
  - Use separate interfaces where it helps:
    - EmployeeCommandStore (Create/Update/Delete)
    - EmployeeQueryStore (GetByID/List)
    - MetricsQueryStore (country/job-title aggregations)
  - SQLite implementations for production; small fakes/stubs for unit tests.
  - Prefer pure functions for calculations (no interface when no IO).

### Testing Strategy

Strict TDD (Red → Green → Refactor):

- Prefer small, focused tests per scenario.
- For HTTP:
  - Use `httptest.NewRecorder` + `httptest.NewRequest`
  - Build a real chi router in tests to exercise routing + middleware + handlers
- For DB:
  - Use an isolated SQLite DB per test (in-memory or temp file)
  - Run schema migration in test setup
- Test layers:
  1. Handler tests (primary): verify HTTP codes + JSend bodies + validation behavior
  2. Repository tests (secondary): verify SQLite persistence semantics
  3. One CRUD lifecycle integration test (optional but high signal)
- Handler tests use fakes for stores/services.
- Repository tests hit SQLite directly.
- Keep mocks minimal; prefer simple fakes/spies.

### API Conventions

- JSend envelopes:
  - 2xx: `{ "status": "success", "data": ... }`
  - 4xx: `{ "status": "fail", "data": { "code": "...", "message": "...", "fields": { "<field>": ["..."] } } }`
  - 5xx: `{ "status": "error", "message": "...", "code": "internal_error" }`
- Validation:
  - Create/Update require: `full_name`, `job_title`, `country`, `salary`
  - Strings are trimmed; empty after trim is invalid
  - `salary` must be a decimal with up to 2 decimal places > 0 (major units)
  - Converted to integer minor units for storage/compute
- Request decoding:
  - Malformed JSON / wrong types return:
    - HTTP 400 with code `validation_error`
    - message exactly: `invalid request body`
- Path params:
  - Non-integer id → 400 `validation_error`
  - id <= 0 → 400 `validation_error`

## Domain Context

Employee fields:

- `id` (server-assigned integer)
- `full_name` (string)
- `job_title` (string)
- `country` (string)
- `salary` (decimal > 0, up to 2 decimal places; stored as integer minor units)

Salary rules (later changes):

- Country-based deductions:
  - India: 10%
  - United States: 12%
  - Others: 0%
    Salary metrics (later changes):
- min/max/avg salary by country
- avg salary by job title

## Important Constraints

- API only (no UI)
- Must persist to SQLite
- Must follow strict TDD and commit frequently to show progress

## External Dependencies

- No external services.
- SQLite is the only persistence dependency.
