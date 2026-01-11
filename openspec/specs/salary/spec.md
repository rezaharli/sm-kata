# salary Specification

## Purpose
TBD - created by archiving change salary-calculation. Update Purpose after archive.
## Requirements
### Requirement: Salary Calculation Endpoint

The system SHALL provide a REST endpoint to calculate deductions and net salary based on the employee's persisted salary and country rules.

- Endpoint: `POST /employees/{id}/salary/calculate`
- Deduction Rules:
  - India: 10% of gross (TDS)
  - United States: 12% of gross (TDS)
  - All other countries: 0% deduction (net = gross)
- Computation:
  - Gross salary MUST be sourced from the employee record in the database (no request payload field).
  - Persisted salary is stored in minor units; use `gross_salary_minor` directly from the employee.
- `tds_amount_minor = gross_salary_minor * tds_rate / 100` (no rounding required)
- `net_salary_minor = gross_salary_minor - tds_amount_minor`
- Responses return major units with 2 decimal places derived from minor units.
- DDD/CQRS:
  - Salary calculation is a read-only use case and MUST NOT mutate state; implement as a command-style handler or query handler using a domain service.
  - Employee lookup uses a query repository (read model).

#### Scenario: Calculate salary for India employee (Success)

- **GIVEN** an employee with id `1` exists and country is "India"
- **AND** the employee salary is `1000.00`
- **WHEN** a POST request is made to `/employees/1/salary/calculate`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format:
  ```json
  {
    "status": "success",
    "data": {
      "employee_id": 1,
      "country": "India",
      "gross_salary": 1000.00,
      "deductions": {
        "tds_rate": 10,
        "tds_amount": 100.00
      },
      "net_salary": 900.00
    }
  }
  ```

#### Scenario: Calculate salary for United States employee (Success)

- **GIVEN** an employee with id `2` exists and country is "United States"
- **AND** the employee salary is `1000.00`
- **WHEN** a POST request is made to `/employees/2/salary/calculate`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format:
  ```json
  {
    "status": "success",
    "data": {
      "employee_id": 2,
      "country": "United States",
      "gross_salary": 1000.00,
      "deductions": {
        "tds_rate": 12,
        "tds_amount": 120.00
      },
      "net_salary": 880.00
    }
  }
  ```

#### Scenario: Calculate salary for other country employee (Success)

- **GIVEN** an employee with id `3` exists and country is "Germany"
- **AND** the employee salary is `1000.00`
- **WHEN** a POST request is made to `/employees/3/salary/calculate`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format:
  ```json
  {
    "status": "success",
    "data": {
      "employee_id": 3,
      "country": "Germany",
      "gross_salary": 1000.00,
      "deductions": {
        "tds_rate": 0,
        "tds_amount": 0.00
      },
      "net_salary": 1000.00
    }
  }
  ```

#### Scenario: Non-existent employee (Not Found)

- **GIVEN** no employee exists with id `999`
- **WHEN** a POST request is made to `/employees/999/salary/calculate`
- **THEN** the response status SHALL be 404 Not Found
- **AND** the response body SHALL be:
  ```json
  {
    "status": "fail",
    "data": {
      "code": "not_found",
      "message": "employee not found"
    }
  }
  ```

#### Scenario: Invalid ID format (Validation Error)

- **WHEN** a POST request is made to `/employees/abc/salary/calculate`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL be:
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "id": ["must be greater than 0"]
      }
    }
  }
  ```

#### Scenario: ID less than or equal to 0 (Validation Error)

- **WHEN** a POST request is made to `/employees/0/salary/calculate`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL be:
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "id": ["must be greater than 0"]
      }
    }
  }
  ```

