# ReconcileFlow Project Brief

ReconcileFlow is a deterministic Go service for importing settlement records
from multiple payment providers and reconciling them against merchant orders.
It is designed for local operation and testing without external services.

## Business workflow

1. Accept CSV or JSON settlement batches scoped by merchant and provider.
2. Parse and normalize currencies, amounts, timestamps, and external references.
3. Validate records and quarantine malformed rows with actionable reasons.
4. Deduplicate retried imports without crossing merchant or provider boundaries.
5. Page records using a stable `(occurred_at, record_id)` cursor and persist
   checkpoints so interrupted imports can resume without loss or duplication.
6. Match settlements to orders and classify matched, missing, duplicated, and
   amount-mismatched records.
7. Create review cases for unresolved differences.
8. Write an append-only audit trail and render deterministic summaries.
9. Expose the workflow through a small CLI with fixture input.

## Engineering constraints

- Use only the Go standard library.
- Target Go 1.23.
- Keep domain types and package boundaries explicit.
- Use injected clocks where time affects behavior.
- Keep output deterministic and suitable for tests.
- Include at least 10 meaningful Go packages/directories, 35 Go source files,
  and 10 test files covering package behavior and an end-to-end workflow.
- `go test ./...`, `go vet ./...`, and `go build ./...` must pass.
- The initial generated project must be healthy. Do not intentionally add a bug
  or mention a future evaluation task.
