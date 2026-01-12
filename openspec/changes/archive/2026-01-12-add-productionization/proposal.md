# Change: Productionization hardening and ops

## Why
The API should be production-ready in a minimal, assessment-friendly way: reliable startup, basic health checks, operational logging, and runnable containerization with documentation.

## What Changes
- Add runtime hardening (startup validation, graceful shutdown, /healthz)
- Add operational logging for DB failures
- Add minimal API documentation
- Add Dockerfile and docker-compose with SQLite persistence

## Impact
- Affected specs: runtime-hardening, observability, api-docs, containerization
- Affected code: HTTP server bootstrap, config loader, routing, repositories, documentation, Docker assets
