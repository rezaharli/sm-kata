# employee Specification

## Purpose
TBD - created by archiving change employee-crud. Update Purpose after archive.
## Requirements
### Requirement: Employee CRUD Endpoints

The system SHALL provide REST endpoints to create, read, update, delete, and list employees, persisted in SQLite.

- Endpoints:
  - POST /employees
  - GET /employees/{id}
  - GET /employees
  - PUT /employees/{id}
  - DELETE /employees/{id}
- Data Model:
  - id: integer, server-assigned, read-only
  - full_name: string
  - job_title: string
  - country: string
  - salary: decimal (major units, up to 2 decimal places; stored as integer minor units)
- DDD/CQRS:
  - Employee aggregate and salary value object live in the domain layer.
  - Employee MUST be created/updated via a domain constructor/function that enforces trimmed non-empty fields and salary_minor > 0.
  - Command handlers handle POST/PUT/DELETE using a command repository (write model).
  - Query handlers handle GET (by id/list) using a query repository (read model).

#### Scenario: Create employee (201 Created)

- **GIVEN** a valid request body: `{ "full_name": "Reza Harli", "job_title": "Engineer", "country": "Indonesia", "salary": 50000.25 }`
- **WHEN** a POST request is made to `/employees`
- **THEN** the response status SHALL be 201 Created
- **AND** the response body SHALL follow the JSend success format, containing the created employee with a server-assigned id.
  ```json
  {
    "status": "success",
    "data": {
      "employee": {
        "id": 1,
        "full_name": "Reza Harli",
        "job_title": "Engineer",
        "country": "Indonesia",
        "salary": 50000.25
      }
    }
  }
  ```
- **AND** the employee record SHALL be persisted in the database.

#### Scenario: Read employee by id (200 OK)

- **GIVEN** an employee with id `1` exists
- **WHEN** a GET request is made to `/employees/1`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format, containing the employee data.
  ```json
  {
    "status": "success",
    "data": {
      "employee": {
        "id": 1,
        "full_name": "Reza Harli",
        "job_title": "Engineer",
        "country": "Indonesia",
        "salary": 50000.25
      }
    }
  }
  ```

#### Scenario: List employees (200 OK)

- **GIVEN** multiple employees exist in the database
- **WHEN** a GET request is made to `/employees`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format, containing an array of employees.

  ```json
  {
    "status": "success",
    "data": {
      "employees": [
        {
          "id": 1,
          "full_name": "Reza Harli",
          "job_title": "Engineer",
          "country": "Indonesia",
          "salary": 50000.25
        },

        {
          "id": 2,
          "full_name": "Jane Doe",
          "job_title": "Manager",
          "country": "United States",
          "salary": 80000.0
        }
      ]
    }
  }
  ```

#### Scenario: Update employee (200 OK)

- **GIVEN** an employee with id `1` exists
- **AND** a valid request body: `{ "full_name": "Reza Harli Updated", "job_title": "Senior Engineer", "country": "Indonesia", "salary": 60000.10 }`
- **WHEN** a PUT request is made to `/employees/1`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format, containing the updated employee data.
- **AND** the employee record SHALL be updated in the database.

#### Scenario: Delete employee (200 OK)

- **GIVEN** an employee with id `1` exists
- **WHEN** a DELETE request is made to `/employees/1`
- **THEN** the response status SHALL be 200 OK
- **AND** the response body SHALL follow the JSend success format with null data.
  ```json
  {
    "status": "success",
    "data": null
  }
  ```
- **AND** the employee record SHALL be removed from the database.

### Requirement: Request and Response Validation

The system SHALL validate all incoming requests and ensure responses adhere to the specified format.

- **JSON Body**: The request body MUST be well-formed JSON.
- **Path Parameters**: The `{id}` path parameter MUST be an integer greater than 0.
- **Payload Fields**:
  - `full_name`: required, string, trimmed length 1–140 characters.
  - `job_title`: required, string, trimmed length 1–100 characters.
  - `country`: required, string, trimmed length 1–100 characters.
  - `salary`: required, decimal number with up to 2 decimal places, greater than 0.
- **PUT Integrity**: PUT requests MUST contain all required fields.

#### Scenario: Malformed JSON in request body (400 Bad Request)

- **WHEN** a POST request is made to `/employees` with a malformed JSON body
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL follow the JSend fail format.
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "invalid request body"
    }
  }
  ```

#### Scenario: Incorrect data type for salary (400 Bad Request)

- **WHEN** a POST request is made with body `{ "salary": null }`
- **AND** `salary` is not a JSON number (strings, booleans, and null are invalid)
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL follow the JSend fail format.
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "invalid request body"
    }
  }
  ```

#### Scenario: Missing fields on create (400 Bad Request)

- **WHEN** a POST request is made with a missing `salary` field
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL follow the JSend fail format, detailing the missing field.
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "salary": ["is required"]
      }
    }
  }
  ```

#### Scenario: Missing fields on update (400 Bad Request)

- **WHEN** a PUT request is made to `/employees/1` with a missing `job_title`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL detail the missing `job_title` field.

#### Scenario: Negative salary (400 Bad Request)

- **WHEN** a POST request is made with `salary: -100.00`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response `data.fields.salary` SHALL contain a message indicating the value must be greater than 0.
- **AND** the response body SHALL follow the JSend fail format.
  ```json
  {
    "status": "fail",
    "data": {
      "code": "validation_error",
      "message": "validation failed",
      "fields": {
        "salary": ["must be greater than 0"]
      }
    }
  }
````

#### Scenario: Non-integer employee id in path (400 Bad Request)

- **WHEN** a GET request is made to `/employees/abc`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL indicate a validation error.

#### Scenario: Zero or negative employee id in path (400 Bad Request)

- **WHEN** a GET request is made to `/employees/0`
- **THEN** the response status SHALL be 400 Bad Request
- **AND** the response body SHALL indicate a validation error.

### Requirement: Error Responses

The system SHALL return consistent, JSend-compliant JSON error envelopes for all failures.

- **Success (2xx)**: `{ "status": "success", "data": { ... } }`
- **Fail (4xx)**: `{ "status": "fail", "data": { "code": "...", "message": "...", "fields": { ... } } }`
- **Error (5xx)**: `{ "status": "error", "message": "..." }`

#### Scenario: Employee not found (404 Not Found)

- **WHEN** a GET request is made to `/employees/999` for a non-existent employee
- **THEN** the response status SHALL be 404 Not Found
- **AND** the response body SHALL follow the JSend fail format.
  ```json
  {
    "status": "fail",
    "data": {
      "code": "not_found",
      "message": "employee not found"
    }
  }
  ```

#### Scenario: Update non-existent employee (404 Not Found)

- **WHEN** a PUT request is made to `/employees/999`
- **THEN** the response status SHALL be 404 Not Found
- **AND** the response body SHALL indicate the employee was not found.

#### Scenario: Delete non-existent employee (404 Not Found)

- **WHEN** a DELETE request is made to `/employees/999`
- **THEN** the response status SHALL be 404 Not Found
- **AND** the response body SHALL indicate the employee was not found.

#### Scenario: Internal server error (500 Internal Server Error)

- **WHEN** an unexpected database error occurs during a request
- **THEN** the response status SHALL be 500 Internal Server Error
- **AND** the response body SHALL follow the JSend error format.
  ```json
  {
    "status": "error",
    "message": "an internal server error occurred",
    "code": "internal_error"
  }
  ```

