# Backpressure And Load Testing

The assignment asks for burst handling up to 10,000 signals/sec and for a clear explanation of backpressure behavior.

## What the backend does

- `POST /api/v1/signals` is protected by a token-bucket rate limiter.
- accepted signals are placed into a bounded Go channel instead of being written synchronously to storage.
- a worker pool drains that queue asynchronously.
- storage writes use retry logic.
- if the queue is saturated, the API rejects excess work rather than letting memory grow without bound.

## Recommended demo runtime profile

For the strongest local presentation on this repository, use:

```bash
INGESTION_QUEUE_SIZE=200000
INGESTION_WORKERS=32
INGESTION_RATE_LIMIT_PER_SEC=30000
```

Those are now the repository defaults for local demos and Docker Compose.

## How to demonstrate it

Start the backend and dependencies, then run:

```bash
cd /Users/saurabhdave/Desktop/IncidentManagementSystem
make load-test
```

That target runs [backend/cmd/loadgen/main.go](/Users/saurabhdave/Desktop/IncidentManagementSystem/backend/cmd/loadgen/main.go), which sends concurrent batched signal traffic to the ingestion endpoint.

## Example manual run

```bash
cd /Users/saurabhdave/Desktop/IncidentManagementSystem/backend
go run ./cmd/loadgen \
  -target http://localhost:8080/api/v1/signals \
  -workers 20 \
  -requests 200 \
  -batch-size 50 \
  -components 12
```

## What to look for

- backend console logs print accepted and processed throughput every 5 seconds.
- the load generator reports accepted vs rejected signals.
- if traffic exceeds configured capacity, you should see either:
  - `429 Too Many Requests` from the rate limiter
  - `503 Service Unavailable` from queue saturation

That behavior is intentional and is the core backpressure safety mechanism for the assignment.

## Practical interpretation

In local testing, the tuned profile clearly improved burst acceptance compared with the earlier conservative runtime settings. The key story to present is not "every signal is persisted at 10k/sec forever"; it is:

- high bursts are absorbed safely into a bounded queue
- responders still get incident creation and live visibility
- overload becomes explicit and controlled once the queue fills

That is the professional, honest way to present the resilience characteristics of this implementation.
