# Change: Employee CRUD API (Go + chi + SQLite)

## Why
Provide a persistent Employee resource to support salary calculation and metrics. Establish a clean REST API surface with validation and consistent errors.

## What Changes
- Add Employee CRUD endpoints:
  - POST /employees
  - GET /employees/{id}
  - GET /employees
  - PUT /employees/{id}
  - DELETE /employees/{id}
- Persist employees in SQLite
- Enforce payload validation for required fields
- Standardize error responses across endpoints
- Implement with Go, chi router, and DDD/CQRS (command/query handlers with split repositories)

## Impact
- Specs: employee capability (new)
- Code: HTTP handlers, routing, validation, repository, SQLite schema

## Success Criteria
- CRUD endpoints return correct status codes and JSON payloads
- Validation prevents invalid data from being stored
- Error responses follow a consistent format
- Unit tests cover happy paths and edge cases

## Out of Scope
- Salary calculation and metrics endpoints (separate changes)
- Authentication/authorization

## Risks
- Data validation edge cases (string trimming, numeric bounds)
- SQLite concurrency behavior under write load

## Rollout
- Single service deployment
- Migrate schema on startup
