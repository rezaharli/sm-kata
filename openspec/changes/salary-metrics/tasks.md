# 1. Implementation (TDD: Red/Green/Refactor)

## 1.1 Repository Aggregation (SQLite)
- [x] 1.1.1 RED: Add failing repo test for country metrics (multiple employees) asserting min/max/avg pulled from employees table (seed explicitly).
- [x] 1.1.2 RED: Add failing repo test for avg precision (no rounding; exact minor-unit division).
- [x] 1.1.3 GREEN: Implement country metrics SQL aggregation (MIN/MAX/SUM plus row tally).
- [x] 1.1.4 GREEN: Compute avg using total salary and number of rows (no rounding; inputs are max 2 decimals).
- [x] 1.1.5 RED: Add failing repo test for country metrics with single employee (min=max=avg=salary).
- [x] 1.1.6 GREEN: Ensure query handles single-row case correctly.
- [x] 1.1.7 RED: Add failing repo test for country metrics returning no rows -> expect empty metrics result.
- [x] 1.1.8 GREEN: Surface empty metrics result when no employees match.
- [x] 1.1.9 REFACTOR: Extract shared aggregation helper struct to reuse for job title metrics.
- [x] 1.1.10 RED: Add failing repo test for job title metrics (multiple employees) asserting avg.
- [x] 1.1.11 GREEN: Implement job title metrics query reusing aggregation helper.
- [x] 1.1.12 RED: Add failing repo test for job title metrics no rows -> expect empty metrics result.
- [x] 1.1.13 GREEN: Return empty metrics result for job title miss.
- [x] 1.1.14 REFACTOR: Ensure repository errors wrap DB errors cleanly for handler mapping.

## 1.2 Query Handler: Country Metrics Endpoint
- [x] 1.2.1 RED: Add failing integration test that GET `/metrics/salary/country/{country}` route is registered (initial 404).
- [x] 1.2.2 GREEN: Register route and stub query handler returning 501/placeholder.
- [x] 1.2.3 RED: Add failing handler test for empty/whitespace country (after URL decode) -> 400 JSend fail `validation_error` with `fields.country`.
- [x] 1.2.4 GREEN: Implement path param parsing/trim validation.
- [x] 1.2.5 RED: Add failing handler test for empty metrics result -> 200 JSend success with empty metrics.
- [x] 1.2.6 GREEN: Map repo empty result to 200 success response.
- [x] 1.2.7 RED: Add failing handler test for DB error (repo error) -> 500 JSend error `internal_error`.
- [x] 1.2.8 GREEN: Propagate unexpected errors to 500 handler.
- [x] 1.2.9 RED: Add failing handler test for success (multiple employees) verifying JSend success envelope and fields `country`, `min_salary`, `max_salary`, `avg_salary`.
- [x] 1.2.10 GREEN: Wire handler to repository and build response payload.
- [x] 1.2.11 REFACTOR: Keep handler thin; reuse existing JSend helpers and shared error mapping utilities.

## 1.3 Query Handler: Job Title Metrics Endpoint
- [x] 1.3.1 RED: Add failing integration test that GET `/metrics/salary/job-title/{jobTitle}` route is registered.
- [ ] 1.3.2 GREEN: Register route and stub query handler.
- [x] 1.3.3 RED: Add failing handler test for empty/whitespace jobTitle (after URL decode) -> 400 JSend fail `validation_error` with `fields.job_title`.
- [ ] 1.3.4 GREEN: Implement job title path param validation.
- [x] 1.3.5 RED: Add failing handler test for empty metrics result -> 200 JSend success with empty metrics.
- [ ] 1.3.6 GREEN: Map repo empty result to 200 success response.
- [x] 1.3.7 RED: Add failing handler test for success verifying JSend success envelope and fields `job_title`, `avg_salary`.
- [ ] 1.3.8 GREEN: Wire handler to repository aggregation helper.
- [x] 1.3.9 RED: Add failing handler test for DB error -> 500 JSend error.
- [ ] 1.3.10 GREEN: Propagate unexpected errors to 500 handler.
- [ ] 1.3.11 REFACTOR: Share validation and response mapping with country handler.

## 1.4 Verification
- [ ] 1.4.1 REFACTOR: Extract interfaces only if tests become painful; keep them small (1–5 methods).
- [ ] 1.4.2 REFACTOR: Split command/query repositories only if it reduces duplication.
- [ ] 1.4.3 VERIFY: Run full suite to confirm scenarios in `specs/metrics/spec.md` are covered (repo + handler).
