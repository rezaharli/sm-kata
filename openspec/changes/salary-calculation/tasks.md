# 1. Implementation (TDD: Red/Green/Refactor)

## 1.1 Domain Logic: Tax Calculator
- [x] 1.1.1 RED: Write failing unit tests for Tax Calculator (India rule) -> 10% deduction
- [ ] 1.1.2 GREEN: Implement Tax Calculator for India
- [x] 1.1.3 RED: Write failing unit tests for Tax Calculator (United States rule) -> 12% deduction
- [ ] 1.1.4 GREEN: Implement Tax Calculator for United States
- [x] 1.1.5 RED: Write failing unit tests for Tax Calculator (Other countries) -> 0% deduction
- [ ] 1.1.6 GREEN: Implement Tax Calculator for default case
- [x] 1.1.7 RED: Write failing unit test for integer math precision (minor units stay exact)
- [ ] 1.1.8 GREEN: Implement integer math (no floats)
- [ ] 1.1.9 REFACTOR: Ensure integer arithmetic and clean interface

## 1.2 Validation & Request Parsing
- [ ] 1.2.1 RED: Write failing test for invalid ID path param -> 400 validation_error
- [ ] 1.2.2 GREEN: Validate ID path param

## 1.3 Command Handler Skeleton & Routing
- [ ] 1.3.1 RED: Write failing integration test for POST /employees/{id}/salary/calculate (404 Not Found for missing route)
- [ ] 1.3.2 GREEN: Register empty command handler and route

## 1.4 Integration: Employee Lookup
- [ ] 1.4.1 RED: Write failing test for non-existent employee ID -> 404 JSend fail
- [ ] 1.4.2 GREEN: Integrate query repo to fetch employee (check existence and salary)
- [ ] 1.4.3 RED: Mock Employee Repo to return employee with specific country + salary for calculation test
- [ ] 1.4.4 GREEN: Wire up Repo result to Calculator logic

## 1.5 Full Calculation Response
- [ ] 1.5.1 RED: Write failing test for full success response structure (JSend data fields)
- [ ] 1.5.2 GREEN: Construct and return full JSend response with deduction details
- [ ] 1.5.3 REFACTOR: Clean up command handler, move logic to domain service as needed

## 1.6 Verification
- [ ] 1.6.1 REFACTOR: Extract interfaces only if tests become painful; keep them small (1–5 methods).
- [ ] 1.6.2 REFACTOR: Split command/query repositories only if it reduces duplication.
- [ ] 1.6.3 REFACTOR: Reuse ParsePositiveIntParam helper from employee-crud.
- [ ] 1.6.4 REFACTOR: Reuse JSend fail/success writers.
- [ ] 1.6.5 VERIFY: Run full test suite covering all scenarios in spec.md
