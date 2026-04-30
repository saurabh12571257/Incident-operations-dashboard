# Assignment Summary

This repository implements the "Mission-Critical Incident Management System (IMS)" brief from the provided PDF.

## Requirements Mapped

- Async processing:
  `POST /api/v1/signals` accepts batched JSON and places signals onto a bounded Go channel consumed by a worker pool.
- Backpressure:
  ingestion is protected by both a token-bucket rate limiter and a bounded queue. When saturation happens, the API rejects excess work instead of letting the process fall over.
- Debouncing:
  only one active work item can exist per component at a time. An in-memory debouncer plus a partial unique index on Postgres prevents duplicate active incidents while every raw signal is still written to Mongo and linked to the same work item.
- Data separation:
  Postgres stores structured work items, RCA, transitions, and timeseries aggregations.
  Mongo stores raw signal payloads as the audit log.
  Redis stores the hot-path dashboard feed.
- Workflow patterns:
  alert routing uses the Strategy pattern.
  work item lifecycle uses the State pattern.
- Mandatory RCA:
  `RESOLVED -> CLOSED` is rejected unless a complete RCA exists.
- MTTR:
  calculated automatically from first signal time to RCA submission time and stored on the work item.
- Observability:
  `GET /health` checks dependent stores and the backend logs throughput every 5 seconds.

## UI Scope

- Live incident feed sorted by severity.
- Incident detail with raw NoSQL-backed signals and transition history.
- RCA form with date-time inputs, category, fix, and prevention steps.
