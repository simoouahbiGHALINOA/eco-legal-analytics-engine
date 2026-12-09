# ECO Legal Analytics Engine

A deterministic Go analytics service for legal-operations records. It reports active workload by assignee, deadline exposure and high-risk work, average completed-matter cycle time, and on-time SLA rate.

Metrics use the supplied matter records: cycle time is `closed_at - opened_at`; SLA rate is on-time completed matters divided by completed matters with a due date. Open matters due in the past are overdue; high risk means a deadline within 72 hours (or overdue) or complexity 5. This is operational measurement, not legal advice.

## Run

```powershell
go run ./cmd/server
```

The server listens on `:8080` (override with `HTTP_ADDR`). `GET /health` checks readiness. `GET /api/v1/metrics` returns an illustrative sample. Submit your own JSON dataset to `POST /api/v1/metrics`:

```json
{
  "as_of": "2026-12-09T12:00:00Z",
  "matters": [
    {
      "id": "MAT-001",
      "assignee": "A. Lawyer",
      "status": "closed",
      "opened_at": "2026-11-01T09:00:00Z",
      "due_at": "2026-12-10T17:00:00Z",
      "closed_at": "2026-12-08T15:00:00Z",
      "complexity": 3
    }
  ]
}
```

Closed matters require `closed_at`; all dates must be RFC 3339. Run a standalone sample with `go run ./cmd/demo`.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project documentation

- [Architecture](docs/architecture.md)
- [Metrics overview](docs/index.html)
