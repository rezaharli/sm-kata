# Change: Salary Calculation API (Go + chi + SQLite)

## Why
Enable users to calculate deductions and net salary based on the employee's persisted salary and country, adhering to specific tax rules for India and the United States. This adds a core domain capability beyond basic CRUD.

## What Changes
- Add Salary Calculation endpoint:
  - POST /employees/{id}/salary/calculate
- Implement deduction logic:
  - India: 10% TDS
  - United States: 12% TDS
  - Others: 0% TDS
- Enforce integer-only arithmetic (no rounding; persisted salary is in minor units)
- Return detailed breakdown (gross, deductions, net)
- Validate path params and reject any request body
- Implement via DDD/CQRS with a command handler and query repository for employee lookup

## Impact
- Specs: salary calculation capability (new)
- Code: New HTTP handler, domain logic for tax calculation, integration with Employee repository (to fetch country and salary)

## Deviation from Exercise
- Gross salary is sourced from the employee record (DB), not from the request payload.
- The request body is rejected if provided.

## Success Criteria
- Endpoint returns correct calculations for India, United States, and other countries
- Inputs are validated (valid ID, no request body)
- Employee existence is verified
- Error responses follow consistent JSend format
- Unit tests cover all tax rules and edge cases

## Out of Scope
- Salary metrics endpoint (separate change)
- Persistence of calculation history (on-the-fly calculation only)
- Authentication/authorization

## Risks
- Rounding errors if integer arithmetic is not strictly followed
- Invalid country codes in existing data (though currently free-text)

## Rollout
- Single service deployment
- No DB schema changes required for this specific feature
