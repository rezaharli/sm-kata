# metrics Specification

## Purpose
TBD - created by archiving change salary-metrics. Update Purpose after archive.
## Requirements
### Requirement: Salary Metrics Endpoints

The system SHALL expose salary metrics aggregated from the persisted employees table.

- Endpoints:
  - GET `/metrics/salary/country/{country}`
  - GET `/metrics/salary/job-title/{jobTitle}`
- Path parameters `country` and `jobTitle` MUST be URL-decoded, trimmed, and non-empty; otherwise return 400 `validation_error` with `fields.country` or `fields.job_title`.
- Aggregations:
  - Country: return `min_salary`, `max_salary`, and `avg_salary`
  - Job Title: return `avg_salary`
  - Persisted salaries use integer minor units; API returns decimal major units.
-   `avg_salary` MUST be derived from minor units using the total salary and number of matching rows, then converted to major units with 2 decimal places (no rounding/flooring; inputs are max 2 decimals).

- Data source: calculations MUST query the `employees` table.
- If no employees match the filter, return 200 with empty metrics (non-null `data`) by design (avoid null aggregates and 404s).
- Unexpected DB errors return 500 `internal_error`.
- DDD/CQRS:
  - Metrics are handled by a query handler using a query repository (read model).

#### Scenario: Country metrics success with multiple employees

- **GIVEN** employees exist with country `India` and salaries `40000.00` and `60000.00`
- **WHEN** a GET request is made to `/metrics/salary/country/India`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format with decimal averages:
  ```json
  {
    "status": "success",
    "data": {
      "country": "India",
      "min_salary": 40000.00,
      "max_salary": 60000.00,
      "avg_salary": 50000.00
    }
  }
  ```

#### Scenario: Country metrics success with single employee

- **GIVEN** a single employee exists with country `Germany` and salary `75000.00`
- **WHEN** a GET request is made to `/metrics/salary/country/Germany`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL show `min_salary: 75000.00`, `max_salary: 75000.00`, and `avg_salary: 75000.00`.

#### Scenario: Country metrics empty result

- **GIVEN** no employees exist for country `Brazil`
- **WHEN** a GET request is made to `/metrics/salary/country/Brazil`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format with empty metrics (non-null data):
  ```json
  {
    "status": "success",
    "data": {
      "country": "Brazil",
      "min_salary": 0.00,
      "max_salary": 0.00,
      "avg_salary": 0.00
    }
  }
  ```

#### Scenario: Country path param empty or whitespace

- **WHEN** a GET request is made to `/metrics/salary/country/%20%20`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL follow the JSend fail format with validation details:
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "country": ["must be present"]
      }
    }
  }
  ```

#### Scenario: Job title metrics success with multiple employees

- **GIVEN** employees exist with job title `Engineer` and salaries `50001.00` and `50002.00`
- **WHEN** a GET request is made to `/metrics/salary/job-title/Engineer`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format with decimal averages:
  ```json
  {
    "status": "success",
    "data": {
      "job_title": "Engineer",
      "avg_salary": 50001.50
    }
  }
  ```

#### Scenario: Job title metrics empty result

- **GIVEN** no employees exist for job title `Designer`
- **WHEN** a GET request is made to `/metrics/salary/job-title/Designer`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format with empty metrics (non-null data):
  ```json
  {
    "status": "success",
    "data": {
      "job_title": "Designer",
      "avg_salary": 0.00
    }
  }
  ```

#### Scenario: Job title path param empty or whitespace

- **WHEN** a GET request is made to `/metrics/salary/job-title/%20`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL include validation details for `job_title`:
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "job_title": ["must be present"]
      }
    }
  }
  ```

#### Scenario: Internal database error

- **GIVEN** the repository returns an unexpected database error when querying salary metrics
- **WHEN** a GET request is made to `/metrics/salary/country/India`
- **THEN** the response status SHALL be 500 Internal Server Error
- **AND** the response body SHALL follow the JSend error format:
  ```json
  {
    "status": "error",
    "message": "an internal server error occurred",
    "code": "internal_error"
  }
  ```

