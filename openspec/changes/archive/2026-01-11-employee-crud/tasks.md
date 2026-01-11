# 1. Implementation (TDD: Red/Green/Refactor)

## 1.1 Bootstrap & DB Schema
- [x] 1.1.1 RED: Write failing test for DB migration (assert table creation)
- [x] 1.1.2 GREEN: Implement SQLite schema migration (create employees table with correct types)
- [x] 1.1.3 REFACTOR: Create test helper to initialize in-memory/temp DB for test isolation

## 1.2 Cross-Cutting: JSend & Error Handling
- [x] 1.2.1 RED: Write failing tests for JSend envelope helpers (success, fail, error)
- [x] 1.2.2 GREEN: Implement JSend helper functions and response types
- [x] 1.2.3 RED: Write failing tests for global error handling (malformed JSON -> 400 "invalid request body")
- [x] 1.2.4 GREEN: Implement middleware/helper for JSON decoding and error formatting
- [x] 1.2.5 REFACTOR: add helper ParsePositiveIntParam()

## 1.3 Create (POST /employees)
- [x] 1.3.1 RED: Write failing test for valid POST (Happy Path) -> 201 JSend success
- [x] 1.3.2 GREEN: Implement command handler + command repo Create (Minimal pass)
- [x] 1.3.3 RED: Write failing tests for validation (missing fields, salary <= 0, wrong types)
- [x] 1.3.4 GREEN: Implement strict payload validation and 400 JSend fail response
- [x] 1.3.5 REFACTOR: Extract validation logic to shared domain helper

## 1.4 Read by ID (GET /employees/{id})
- [x] 1.4.1 RED: Write failing test for existing ID (Happy Path) -> 200 JSend success
- [x] 1.4.2 GREEN: Implement query handler + query repo GetByID
- [x] 1.4.3 RED: Write failing test for non-existent ID -> 404 JSend fail
- [x] 1.4.4 GREEN: Implement Not Found handling
- [x] 1.4.5 RED: Write failing tests for invalid ID (non-int, id <= 0) -> 400 JSend fail
- [x] 1.4.6 GREEN: Implement Path Parameter validation
- [x] 1.4.7 REFACTOR: Clean up handler and error mapping

## 1.5 List (GET /employees)
- [x] 1.5.1 RED: Write failing test for list employees (Happy Path) -> 200 JSend success
- [x] 1.5.2 GREEN: Implement query handler + query repo List
- [x] 1.5.3 REFACTOR: Ensure consistent JSend array envelope

## 1.6 Update (PUT /employees/{id})
- [x] 1.6.1 RED: Write failing test for valid update (Happy Path) -> 200 JSend success
- [x] 1.6.2 GREEN: Implement command handler + command repo Update
- [x] 1.6.3 RED: Write failing tests for missing fields (strict full replace) -> 400 JSend fail
- [x] 1.6.4 GREEN: Implement Strict Validation (require all fields)
- [x] 1.6.5 RED: Write failing test for non-existent ID -> 404 JSend fail
- [x] 1.6.6 GREEN: Handle Not Found on Update
- [x] 1.6.7 REFACTOR: Reuse validation logic from Create

## 1.7 Delete (DELETE /employees/{id})
- [x] 1.7.1 RED: Write failing test for delete (Happy Path) -> 200 JSend success (null data)
- [x] 1.7.2 GREEN: Implement command handler + command repo Delete
- [x] 1.7.3 RED: Write failing test for non-existent ID -> 404 JSend fail
- [x] 1.7.4 GREEN: Handle Not Found on Delete
- [x] 1.7.5 REFACTOR: Ensure clean separation of concerns in handler

## 1.8 Verification
- [x] 1.8.1 REFACTOR: Extract interfaces only if tests become painful; keep them small (1–5 methods).
- [x] 1.8.2 REFACTOR: Split command/query repositories only if it reduces duplication.
- [x] 1.8.3 REFACTOR: Review all endpoints for consistent JSend structure
- [x] 1.8.4 VERIFY: Run full test suite covering all scenarios in spec.md
