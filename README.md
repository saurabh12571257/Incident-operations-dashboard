# Incident Management System

A production-minded Incident Management System (IMS) with a Go backend and a React + Tailwind frontend. The implementation is designed around noisy distributed environments where signals arrive fast, persistence can lag, and responders need a clean workflow from alert to RCA-backed closure.

## Stack

- Backend: Go, Chi, PGX, Redis client, MongoDB driver
- Frontend: React 19, TypeScript, Tailwind CSS v4, React Query, React Hook Form
- Infrastructure: Docker Compose, Postgres, MongoDB, Redis

## Architecture

```mermaid
flowchart LR
    A["Signal Producers"] --> B["Ingestion API\nPOST /api/v1/signals"]
    B --> C["Rate Limiter"]
    C --> D["Bounded In-Memory Queue"]
    D --> E["Worker Pool"]
    E --> F["Debouncer + Alert Strategy"]
    F --> G["Postgres\nWork Items + RCA + Aggregations"]
    F --> H["MongoDB\nRaw Signal Audit Log"]
    F --> I["Redis\nHot Dashboard Cache"]
    G --> J["Dashboard API"]
    H --> J
    I --> J
    J --> K["React Dashboard"]
```

## Key Design Decisions

- Async ingestion with backpressure:
  incoming signals are accepted into a bounded channel and processed by workers. If the queue is saturated, the API rejects excess load instead of allowing memory growth to explode.
- Debounced incident creation:
  the service keeps an in-memory active-incident map and Postgres enforces a partial unique index so a component can only have one active work item at a time.
- Separated storage roles:
  Postgres is the source of truth for workflows and aggregations, MongoDB stores the raw payload audit trail, and Redis keeps the live dashboard hot.
- Workflow engine:
  Strategy pattern selects alert severity/channel by component type, while State pattern enforces `OPEN -> INVESTIGATING -> RESOLVED -> CLOSED`.
- Mandatory RCA:
  closing an incident is impossible until a complete RCA exists.

## Local Run

### Option 1: Docker Compose

```bash
docker compose up --build
```

Frontend: [http://localhost:4173](http://localhost:4173)  
Backend: [http://localhost:8080](http://localhost:8080)  
Health: [http://localhost:8080/health](http://localhost:8080/health)

### Option 2: Run Services Separately

```bash
cd backend && go run ./cmd/api
cd frontend && npm install && npm run dev
```

## Recommended Demo Profile

The repository now defaults to a more presentation-friendly ingestion profile:

- `INGESTION_QUEUE_SIZE=200000`
- `INGESTION_WORKERS=32`
- `INGESTION_RATE_LIMIT_PER_SEC=30000`

Why this profile:

- it absorbs bursts much better than the initial conservative defaults
- it keeps backpressure explicit instead of letting memory grow indefinitely
- it produces a stronger assignment demo when paired with the load generator

If you want to override locally, export your own values before starting the backend.

## Seed Sample Incidents

From the repository root:

```bash
make sample
```

Or directly:

```bash
cd backend && go run ./cmd/simulate -input ../samples/failure-burst.json
```

## Load Test

To exercise the async ingestion path and demonstrate backpressure behavior:

```bash
make load-test
```

Details are documented in [docs/backpressure-and-load-testing.md](/Users/saurabhdave/Desktop/IncidentManagementSystem/docs/backpressure-and-load-testing.md).

### Interpreting the demo correctly

The current architecture is optimized first for resilience:

- the queue can absorb bursts far above steady-state write throughput
- persistence is intentionally protected by rate limiting and bounded buffering
- once the queue fills, excess work is rejected cleanly instead of crashing the service

That means the most honest demo claim is:
"The system safely absorbs high bursts, surfaces throughput, and degrades gracefully under overload."

## API Surface

- `POST /api/v1/signals`
- `GET /api/v1/dashboard`
- `GET /api/v1/incidents/:id`
- `PATCH /api/v1/incidents/:id/status`
- `PUT /api/v1/incidents/:id/rca`
- `GET /health`

## Backpressure Handling

The assignment explicitly asked how slow persistence is handled without crashing the system.

- The HTTP ingestion layer is rate limited with a token bucket.
- Accepted signals enter a bounded in-memory queue instead of writing synchronously to storage.
- A worker pool drains the queue and writes with retry logic.
- When the queue fills, the API returns a failure response for the excess work instead of continuing to allocate memory.

That combination keeps the system responsive under bursts while making overload visible instead of silent.

## Verification

- Backend tests:
  `cd backend && go test ./...`
- Backend linting:
  `cd backend && go vet ./...`
- Frontend linting:
  `cd frontend && npm run lint`
- Frontend build:
  `cd frontend && npm run build`

## Repository Layout

- [backend](/Users/saurabhdave/Desktop/IncidentManagementSystem/backend)
- [frontend](/Users/saurabhdave/Desktop/IncidentManagementSystem/frontend)
- [docs/spec-summary.md](/Users/saurabhdave/Desktop/IncidentManagementSystem/docs/spec-summary.md)
- [docs/implementation-plan.md](/Users/saurabhdave/Desktop/IncidentManagementSystem/docs/implementation-plan.md)
- [docs/repository-build-prompt.md](/Users/saurabhdave/Desktop/IncidentManagementSystem/docs/repository-build-prompt.md)
- [docs/backpressure-and-load-testing.md](/Users/saurabhdave/Desktop/IncidentManagementSystem/docs/backpressure-and-load-testing.md)
- [samples/failure-burst.json](/Users/saurabhdave/Desktop/IncidentManagementSystem/samples/failure-burst.json)
