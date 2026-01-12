## 1. RED
- [ ] 1.1 Add handler test for GET /healthz returning 200 + JSend success
- [ ] 1.2 Add handler test for /healthz when DB ping fails (if DB required)
- [ ] 1.3 Add unit test for config validation failing on missing env vars
- [ ] 1.4 Add unit test for repository error logging with operation name
- [ ] 1.5 Define documentation target (OpenAPI file or README section)
- [ ] 1.6 Define container runtime requirements (ports, env vars, DB path)

## 2. GREEN
- [ ] 2.1 Implement /healthz handler with JSend success body
- [ ] 2.2 Wire optional DB ping in /healthz path
- [ ] 2.3 Add startup config validation with clear error logging
- [ ] 2.4 Implement graceful shutdown on SIGINT/SIGTERM with timeout
- [ ] 2.5 Log DB failures for create/get/list/update/delete/metrics/calc operations
- [ ] 2.6 Ensure logs include operation name and error text
- [ ] 2.7 Document employee CRUD endpoints with request/response examples
- [ ] 2.8 Document salary calculation and salary metrics with examples
- [ ] 2.9 Document /healthz and all error envelopes in JSend format
- [ ] 2.10 Add multi-stage Dockerfile with minimal runtime image
- [ ] 2.11 Run as non-root user when feasible
- [ ] 2.12 Add docker-compose.yml with env vars, volume for SQLite, and port exposure
- [ ] 2.13 Document how to run locally with compose

## 3. REFACTOR
- [ ] 3.1 Extract shared health/status response helpers
- [ ] 3.2 Simplify shutdown wiring and keep handler thin
- [ ] 3.3 Centralize DB error logging to avoid duplication
- [ ] 3.4 Keep images and compose file minimal and assessment-friendly
- [ ] 3.5 Keep documentation examples minimal and consistent with JSend and validation rules
