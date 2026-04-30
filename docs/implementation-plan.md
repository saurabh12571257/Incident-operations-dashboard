# Implementation Plan

## Backend

1. Create a Go service with clear domain, workflow, repository, ingestion, and HTTP layers.
2. Use Postgres as the transactional source of truth for work items and RCA records.
3. Use MongoDB as the raw-signal audit store.
4. Use Redis as the hot dashboard cache.
5. Add retry logic, throughput metrics, rate limiting, and queue-based async processing.

## Frontend

1. Build a React + TypeScript dashboard with Tailwind CSS.
2. Keep the layout operator-friendly and information dense, inspired by incident tooling and Grafana-like panel structure.
3. Poll the backend for live updates using React Query.
4. Keep RCA and status transition actions tightly aligned to backend workflow rules.

## Delivery

1. Add Dockerfiles and Docker Compose for a single-command local environment.
2. Add sample signal payloads and a small sender utility.
3. Verify formatting, linting, build, and tests before handoff.
