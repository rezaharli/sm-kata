## 1. RED
- [x] 1.1 Add handler test for GET /healthz returning 200 + JSend success
- [x] 1.2 Add handler test for /healthz when DB ping fails (if DB required)
- [x] 1.3 Add unit test for config validation failing on missing env vars
- [x] 1.4 Add unit test for repository error logging with operation name
- [x] 1.5 Define documentation target (OpenAPI file or README section)
- [x] 1.6 Define container runtime requirements (ports, env vars, DB path)

## 2. GREEN
- [x] 2.1 Implement /healthz handler with JSend success body
- [x] 2.2 Wire optional DB ping in /healthz path
- [x] 2.3 Add startup config validation with clear error logging
- [x] 2.4 Implement graceful shutdown on SIGINT/SIGTERM with timeout
- [x] 2.5 Log DB failures for create/get/list/update/delete/metrics/calc operations
- [x] 2.6 Ensure logs include operation name and error text
- [x] 2.7 Document employee CRUD endpoints with request/response examples
- [x] 2.8 Document salary calculation and salary metrics with examples
- [x] 2.9 Document /healthz and all error envelopes in JSend format
- [x] 2.10 Add multi-stage Dockerfile with minimal runtime image
- [x] 2.11 Run as non-root user when feasible
- [x] 2.12 Add docker-compose.yml with env vars, volume for SQLite, and port exposure
- [x] 2.13 Document how to run locally with compose

## 3. REFACTOR
- [x] 3.1 Extract shared health/status response helpers
- [x] 3.2 Simplify shutdown wiring and keep handler thin
- [x] 3.3 Centralize DB error logging to avoid duplication
- [x] 3.4 Keep images and compose file minimal and assessment-friendly
- [x] 3.5 Keep documentation examples minimal and consistent with JSend and validation rules
