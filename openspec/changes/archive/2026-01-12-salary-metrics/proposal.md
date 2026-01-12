# Change: Salary Metrics API (Go + chi + SQLite)

## Why
Expose aggregated salary metrics by country and job title to fulfill the kata requirements and surface insights beyond CRUD and per-employee calculations.

## What Changes
- Add salary metrics endpoints:
  - GET `/metrics/salary/country/{country}` returning min, max, and averaged salary
  - GET `/metrics/salary/job-title/{jobTitle}` returning averaged salary
- Validate country/jobTitle path params (URL-decoded, trimmed, non-empty) with JSend validation errors on failure
- Return empty metrics when no employees match the filter (do not return null metrics)
- Compute aggregates from the employees table (MIN/MAX/SUM and row tally) with decimal averages and consistent JSend envelopes
- Keep handlers thin by using a query handler/query repository and existing JSend/error helpers

## Impact
- Specs: new metrics capability added under this change
- Code: new repository query for salary metrics, HTTP routes/handlers, tests (repo + handlers) leveraging existing SQLite + JSend utilities

## Success Criteria
- Metrics endpoints return correct min/max/avg from persisted employees
- Path param validation errors and not-found cases use the standard JSend fail envelope and codes
- Unexpected DB issues surface as JSend error with `internal_error`
- Tests cover repository aggregation and HTTP handlers per the spec scenarios

## Out of Scope
- Changes to employee CRUD or salary calculation behavior
- Authentication/authorization or rate limiting

## Risks
- Integer averaging mistakes leading to incorrect results
- SQL aggregation edge cases or NULL handling if no rows are returned
- Inconsistent path parameter trimming/decoding could produce false negatives

## Rollout
- Single service deployment; no schema changes
- Validate via automated tests; no migration required
