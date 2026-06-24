# on-call-agent

A small Go CLI that turns an incident summary into a practical on-call triage plan.

The agent is deterministic and local: it does not call an external AI service. It is intended as a baseline incident-response helper that can be extended with real telemetry, paging, runbook, or LLM integrations later.

## Run

```bash
go run .
```

Example:

```bash
go run . \
  --service checkout \
  --owner payments \
  --severity critical \
  --summary "checkout is unavailable for EU users" \
  --signal "5xx above 20%" \
  --signal "rollback candidate identified" \
  --runbook "https://example.com/runbooks/checkout"
```

JSON output:

```bash
go run . --service api --summary "latency and 5xx errors" --json
```

## Test

```bash
go test ./...
```
